package postgres

import (
	"errors"
	"slices"
	"testing"

	"gonversatin/internal/workingcontext"
)

// 从已有普通对话的库并发启动，初始化不能占用旧会话或遗留空白会话。
func TestEnsureDoll(t *testing.T) {
	ctx := t.Context()
	s, db := migratedStore(t, "0008_dolls.sql", "INSERT INTO conversations DEFAULT VALUES")
	if _, err := s.GetDoll(ctx); !errors.Is(err, ErrConversationMissing) {
		t.Fatal(err)
	}
	results := make(chan error, 3)
	for range cap(results) {
		go func() { results <- s.EnsureDoll(ctx) }()
	}
	for range cap(results) {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	d, err := s.GetDoll(ctx)
	if err != nil || d.ID <= 0 || d.ConversationID == 1 {
		t.Fatal(d, err)
	}
	var valid bool
	err = db.QueryRow(ctx, `SELECT count(*) = 2 AND count(doll_id) = 1
		AND bool_or(id = 1 AND doll_id IS NULL) FROM conversations`).Scan(&valid)
	if err != nil || !valid {
		t.Fatal("初始化破坏原有会话或重复创建", err)
	}
	if _, err := db.Exec(ctx, "UPDATE dolls SET conversation_id = 1"); err == nil {
		t.Fatal("不应允许指向普通对话")
	}
}

// 先模拟正在执行的聊天，再让两个标签页同时重置。只能生成一个新会话。
func TestResetDoll(t *testing.T) {
	ctx := t.Context()
	s, db := integrationStore(t)
	if err := s.EnsureDoll(ctx); err != nil {
		t.Fatal(err)
	}
	old, err := s.GetDoll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	seedTurns(t, s, old.ConversationID, 1, 1)
	err = s.WithRun(ctx, old.ConversationID, func(workingcontext.Journal) error {
		_, err := s.ResetDoll(ctx, old)
		return err
	})
	if !errors.Is(err, ErrConversationBusy) {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for range cap(results) {
		go func() {
			_, err := s.ResetDoll(ctx, old)
			results <- err
		}()
	}
	a, b := <-results, <-results
	if a != nil {
		a, b = b, a
	}
	if a != nil || !errors.Is(b, ErrDollReset) {
		t.Fatal(a, b)
	}
	current, err := s.GetDoll(ctx)
	if err != nil || current.ID != old.ID || current.ConversationID == old.ConversationID {
		t.Fatal(current, err)
	}
	if page, err := s.DollTranscript(ctx, current, 0, 10); err != nil || len(page) != 0 {
		t.Fatal(page, err)
	}
	if _, err := s.DollTranscript(ctx, old, 0, 10); !errors.Is(err, ErrDollReset) {
		t.Fatal(err)
	}
	// 模拟在重置前已通过解析、重置后才申请执行锁的请求。
	err = s.WithRun(ctx, old.ConversationID, func(workingcontext.Journal) error {
		return errors.New("旧会话不应继续执行")
	})
	if !errors.Is(err, ErrDollReset) {
		t.Fatal(err)
	}
	if ids, err := s.PendingConversations(ctx, 10); err != nil || len(ids) != 0 {
		t.Fatal(ids, err)
	}
	var kept bool
	err = db.QueryRow(ctx, `SELECT (SELECT count(*) FROM conversations WHERE doll_id=$1)=2
		AND (SELECT count(*) FROM messages WHERE conversation_id=$2)=2`, old.ID, old.ConversationID).Scan(&kept)
	if err != nil || !kept {
		t.Fatal("旧记录丢失或产生多余会话", err)
	}
}

// 即使知道真实 ID，普通聊天也无法查看或续聊 Doll。短期整理仍覆盖当前会话。
func TestDollIsolation(t *testing.T) {
	ctx := t.Context()
	s, _ := integrationStore(t)
	if err := s.EnsureDoll(ctx); err != nil {
		t.Fatal(err)
	}
	d, err := s.GetDoll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	seedTurns(t, s, d.ConversationID, 1, 2)
	if _, err := s.ResolveConversation(ctx, d.ConversationID); !errors.Is(err, ErrConversationMissing) {
		t.Fatal(err)
	}
	if _, err := s.Transcript(ctx, d.ConversationID, 0, 10); !errors.Is(err, ErrConversationMissing) {
		t.Fatal(err)
	}
	if list, err := s.Conversations(ctx, nil, 0, 10); err != nil || len(list) != 0 {
		t.Fatal(list, err)
	}
	page, err := s.DollTranscript(ctx, d, 0, 1)
	if err != nil || len(page) != 1 || page[0].Seq != 3 {
		t.Fatal(page, err)
	}
	if ids, err := s.PendingConversations(ctx, 10); err != nil || !slices.Equal(ids, []int64{d.ConversationID}) {
		t.Fatal(ids, err)
	}
}
