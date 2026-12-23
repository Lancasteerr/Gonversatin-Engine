package postgres

import (
	"context"
	"testing"

	"gonversatin/internal/conversation"
	"gonversatin/internal/dreaming"
	"gonversatin/internal/snapshot"
	"gonversatin/internal/workingcontext"
)

func TestPublishAndConsumeOnce(t *testing.T) {
	store, _ := integrationStore(t)
	ctx := t.Context()
	id, err := store.ResolveConversation(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	manager := workingcontext.Manager{Store: store, Budget: workingcontext.DefaultBudget()}
	err = manager.WithRun(ctx, id, func(w *workingcontext.WorkingContext) error {
		if _, err := w.Append(ctx, conversation.Message{Kind: conversation.User, Text: "用户"}); err != nil {
			return err
		}
		return w.Finish(ctx, "答复", []string{"记忆一", "记忆二"})
	})
	if err != nil {
		t.Fatal(err)
	}
	if visible, err := store.PublishedSnapshot(ctx); err != nil || len(visible) != 0 {
		t.Fatal("未发布的记忆不可见", err)
	}
	cur, tree, batch, err := store.DreamBatch(ctx, 8)
	if err != nil || cur != 0 || len(tree) != 0 || len(batch) != 2 {
		t.Fatalf("初始状态不正确 %v", err)
	}
	tree = snapshot.Tree{{ID: "a", Title: "主题", LastActiveAt: batch[0].ObservedAt}}
	if ok, err := store.PublishSnapshot(ctx, cur, batch[0].ID, tree); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if visible, err := store.PublishedSnapshot(ctx); err != nil || len(visible) != 1 || visible[0].Title != "主题" {
		t.Fatal("已发布快照读取失败", err)
	}
	// 并发任务持有过期游标，不能覆盖新版本或越过第二条。
	if ok, err := store.PublishSnapshot(ctx, cur, batch[1].ID, snapshot.Tree{}); err != nil || ok {
		t.Fatal(ok, err)
	}
	calls := 0
	job := dreaming.DreamRun{Store: store, BatchSize: 8, MaxSteps: 2, InputTokens: 30000, OutputTokens: 1000,
		Complete: func(context.Context, conversation.ModelRequest) (conversation.Message, error) {
			calls++
			return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Completed":true}`}, nil
		}}
	for _, want := range []bool{true, false} {
		if ok, err := job.Run(ctx); err != nil || ok != want {
			t.Fatal(ok, err)
		}
	}
	next, nodes, remaining, err := store.DreamBatch(ctx, 8)
	if err != nil || next != batch[1].ID || calls != 1 || len(remaining) != 0 || len(nodes) != 1 || !nodes[0].LastActiveAt.Equal(tree[0].LastActiveAt) {
		t.Fatal("无变化发布丢失原快照", err)
	}
}
