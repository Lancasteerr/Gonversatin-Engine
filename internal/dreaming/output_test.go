package dreaming

import (
	"context"
	"errors"
	"testing"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/snapshot"
)

// 取消与完成同时到达时，不能越过已发布的游标。没有编辑则只推进游标。
func TestDreamCompletionWithoutEdits(t *testing.T) {
	for _, cancelBeforeReply := range []bool{false, true} {
		ctx, cancel := context.WithCancel(t.Context())
		s := &dreamStore{tree: snapshot.Tree{{ID: "a", Title: "原主题"}}, batch: []snapshot.Memory{{ID: 5, Content: "已有信息", ObservedAt: time.Now()}}}
		job := DreamRun{Store: s, BatchSize: 1, MaxSteps: 1, InputTokens: 16000, OutputTokens: 512}
		job.Complete = func(context.Context, conversation.ModelRequest) (conversation.Message, error) {
			if cancelBeforeReply {
				cancel()
			}
			return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Completed":true}`}, nil
		}
		ok, err := job.Run(ctx)
		cancel()
		if cancelBeforeReply {
			if ok || !errors.Is(err, context.Canceled) || s.cursor != 0 {
				t.Fatal(ok, err, s.cursor)
			}
		} else if !ok || err != nil || s.cursor != 5 {
			t.Fatal(ok, err, s.cursor)
		}
		if len(s.tree) != 1 || s.tree[0].ID != "a" {
			t.Fatal("无编辑时覆盖了快照")
		}
	}
}
