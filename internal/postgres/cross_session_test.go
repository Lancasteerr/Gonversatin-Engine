package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/dreaming"
	"gonversatin/internal/runtime"
	"gonversatin/internal/snapshot"
	"gonversatin/internal/tools"
	"gonversatin/internal/workingcontext"
)

type chatModel func(conversation.ModelRequest) conversation.Message

func (f chatModel) Complete(_ context.Context, r conversation.ModelRequest) (conversation.Message, error) {
	return f(r), nil
}

// 真实持久化路径，模型用确定的输入输出代替。跨会话只传递已发布的快照。
func TestCrossSessionDream(t *testing.T) {
	store, db := integrationStore(t)
	ctx := t.Context()
	chat := func(prompt string, model chatModel) string {
		t.Helper()
		id, err := store.ResolveConversation(ctx, 0)
		if err != nil {
			t.Fatal(err)
		}
		agent := runtime.Runtime{Context: workingcontext.Manager{Store: store, Budget: workingcontext.DefaultBudget()},
			Model: model, Tools: tools.NewRegistry(), RunTimeout: 5 * time.Second, ToolTimeout: time.Second, MaxSteps: 1}
		answer, err := agent.RunChat(ctx, id, prompt)
		if err != nil {
			t.Fatal(err)
		}
		return answer
	}
	reply := chat("原始会话 A", func(_ conversation.ModelRequest) conversation.Message {
		return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Reply":"仅会话 A 回复","Memories":["用户决定项目首版使用快照，因为规模可控。"]}`}
	})
	if reply != "仅会话 A 回复" {
		t.Fatal(reply)
	}
	var saved string
	if err := db.QueryRow(ctx, `SELECT content->>'text' FROM messages WHERE kind='assistant_final'`).Scan(&saved); err != nil || saved != reply {
		t.Fatal("历史泄漏内部记忆", err)
	}
	steps := 0
	dream := dreaming.DreamRun{Store: store, BatchSize: 8, MaxSteps: 3, InputTokens: 30720, OutputTokens: 2048,
		Complete: func(_ context.Context, r conversation.ModelRequest) (conversation.Message, error) {
			steps++
			for _, m := range r.Messages {
				if strings.Contains(m.Text, "会话 A") {
					t.Fatal("整理输入包含原始对话")
				}
			}
			if steps == 1 {
				var batch []snapshot.Memory
				if err := json.Unmarshal([]byte(r.Messages[2].Text), &batch); err != nil || len(batch) != 1 || !strings.Contains(batch[0].Content, "用户决定") {
					t.Fatal(batch, err)
				}
				args := fmt.Sprintf(`{"title":"本项目","content":"首版使用快照，因规模可控。","memory_ids":[%d]}`, batch[0].ID)
				return conversation.Message{Kind: conversation.AssistantToolCalls, ToolCalls: []conversation.ToolCall{{ID: "create", Name: "create_node", Arguments: args}}}, nil
			}
			return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Completed":true}`}, nil
		}}
	if changed, err := dream.Run(ctx); err != nil || !changed {
		t.Fatal(err)
	}
	chat("会话 B", func(r conversation.ModelRequest) conversation.Message {
		if len(r.Messages) != 3 || r.RuntimeContext != "" {
			t.Fatal("新会话不应带入旧会话历史")
		}
		body := r.Messages[1].Text
		if !strings.Contains(body, "首版使用快照，因规模可控") || strings.Contains(body, "用户决定") || strings.Contains(body, "会话 A") {
			t.Fatal(body)
		}
		return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Reply":"收到","Memories":[]}`}
	})
	if changed, err := dream.Run(ctx); err != nil || changed || steps != 2 {
		t.Fatal("空数组不触发 DreamRun", err)
	}
}
