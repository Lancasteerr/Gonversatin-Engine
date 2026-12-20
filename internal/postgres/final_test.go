package postgres

import (
	"context"
	"testing"

	"gonversatin/internal/conversation"
	"gonversatin/internal/workingcontext"
)

// 多会话同时写入时，每一批的顺序与来源仍然可追溯。失败时只保留先前的用户输入。
func TestFinalAtomicity(t *testing.T) {
	store, db := integrationStore(t)
	ctx := t.Context()
	save := func(ctx context.Context, items []string) error {
		id, err := store.ResolveConversation(ctx, 0)
		if err != nil {
			return err
		}
		return store.WithRun(ctx, id, func(j workingcontext.Journal) error {
			seq, err := j.Append(ctx, conversation.Message{RunID: "r", Kind: conversation.User, Text: "输入"})
			if err != nil {
				return err
			}
			_, err = j.Finish(ctx, conversation.Message{RunID: "r", Kind: conversation.AssistantFinal, Text: "答复"}, seq, items)
			return err
		})
	}
	if err := save(ctx, []string{"本轮应回滚", ""}); err == nil {
		t.Fatal("缺少回滚")
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- save(ctx, []string{"甲", "乙"}) }()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	var count int
	var records string
	err := db.QueryRow(ctx, `SELECT (SELECT count(*) FROM messages WHERE kind='assistant_final'),
 string_agg(content_text, '' ORDER BY id) FROM (
 SELECT m.id,m.content AS content_text FROM memories m JOIN messages u ON
 (m.conversation_id,m.source_seq,m.observed_at)=(u.conversation_id,u.seq,u.created_at)
 WHERE u.kind='user') AS verified`).Scan(&count, &records)
	if err != nil || count != 2 || records != "甲乙甲乙" {
		t.Fatalf("提交不完整 %d %s %v", count, records, err)
	}
}
