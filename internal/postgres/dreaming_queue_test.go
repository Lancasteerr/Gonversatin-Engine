package postgres

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gonversatin/internal/conversation"
	"gonversatin/internal/dreaming"
	"gonversatin/internal/workingcontext"
)

// 在首个执行者推理期间，用另一个 Store 模拟 CLI 争用同一批数据。
func TestDreamingJobsExcludeDuplicateInference(t *testing.T) {
	store, db := integrationStore(t)
	ctx := t.Context()
	id, err := store.ResolveConversation(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	seedTurns(t, store, id, 1, 1)
	if _, err := db.Exec(ctx, `INSERT INTO memories(content,conversation_id,source_seq,observed_at)
        VALUES ('个人记忆',$1,1,now())`, id); err != nil {
		t.Fatal(err)
	}

	other := &Store{config: store.config.Copy()}
	budget := workingcontext.DefaultBudget()
	cli := dreaming.NewJobs(other, func(context.Context, conversation.ModelRequest) (conversation.Message, error) {
		t.Fatal("争用同一批数据不应再次推理")
		return conversation.Message{}, nil
	}, budget, nil, 8)
	calls := 0
	jobs := dreaming.NewJobs(store, func(ctx context.Context, req conversation.ModelRequest) (conversation.Message, error) {
		calls++
		compete := cli.RunShortTerm
		reply := `{"Summaries":[{"run_id":"run1","summary":"正式概要"}]}`
		if len(req.Tools) != 0 {
			compete, reply = cli.RunSnapshot, `{"Completed":true}`
		}
		if err := compete(ctx); err == nil || !strings.Contains(err.Error(), "其他进程") {
			t.Fatalf("手动作业应明确提示占用: %v", err)
		}
		// 后台推理不得阻塞相同会话的前台执行。
		if err := other.WithRun(ctx, id, func(workingcontext.Journal) error { return nil }); err != nil {
			t.Fatal(err)
		}
		return conversation.Message{Kind: conversation.AssistantFinal, Text: reply}, nil
	}, budget, nil, 8)
	for _, run := range []func(context.Context) error{jobs.RunShortTerm, jobs.RunSnapshot, cli.RunShortTerm, cli.RunSnapshot} {
		if err := run(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if pending, err := store.HasPendingMemories(ctx); err != nil || pending || calls != 2 {
		t.Fatalf("发布后应无积压，推理次数=%d，待处理=%v，错误=%v", calls, pending, err)
	}
}

// 取消时使用独立清理上下文关闭连接，下一轮可以重新获取同一把锁。
func TestDreamLockReleasedOnCancel(t *testing.T) {
	store, _ := integrationStore(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	locked, err := store.WithDreamLock(ctx, 0, func() error {
		cancel()
		return ctx.Err()
	})
	if !locked || !errors.Is(err, context.Canceled) {
		t.Fatal(locked, err)
	}
	locked, err = store.WithDreamLock(t.Context(), 0, func() error { return nil })
	if !locked || err != nil {
		t.Fatal(locked, err)
	}
}
