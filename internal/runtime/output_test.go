package runtime

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/modeloutput"
	"gonversatin/internal/workingcontext"
)

// 只有唯一、合法的 Reply 可以交付。重复记忆不能采用最后一项覆盖前面的做法。
func TestStrictChatFields(t *testing.T) {
	for _, text := range []string{
		`{"Reply":"a","Reply":"b","Memories":[]}`, `{"reply":"a","Memories":[]}`,
		`{"Reply":"a","extra":null}`, `{"Reply":"a"}{}`, `{"Reply":"a\u0000b"}`,
		"{\"Reply\":\"ok\",\"Memories\":[]}\n```",
	} {
		if _, err := chatOutput.parseFinal(text); !errors.Is(err, modeloutput.ErrInvalid) {
			t.Errorf("应拒绝 %s", text)
		}
	}
	got, err := chatOutput.parseFinal(`{"Reply":"a","Memories":["b"],"Memories":[]}`)
	if err != nil || got.Reply != "a" || !got.CaptureFailed || got.Memories != nil {
		t.Fatal(got, err)
	}
}

func TestOnlyChatCanCapture(t *testing.T) {
	for _, p := range []outputPolicy{0, 99} {
		if p.schema().Name != "reply_only" || strings.Contains(string(p.schema().Schema)+p.prompt(), "Memories") {
			t.Fatal("禁采协议中包含记忆指令")
		}
		if _, err := p.parseFinal(`{"Reply":"a","Memories":["b"]}`); err == nil {
			t.Fatal("禁采任务收到了记忆字段")
		}
		got, err := p.parseFinal(`{"Reply":"a"}`)
		if err != nil || got.CaptureFailed || got.Reply != "a" {
			t.Fatal(got, err)
		}
		got.Memories = []string{"不应写入"}
		if p.memories(got) != nil {
			t.Fatal("禁采任务通过了写入检查")
		}
	}
}

// 从恰好可用的窗口减去一个单位，确认协议在历史裁剪前已经计入必需输入。
func TestChatSchemaBudget(t *testing.T) {
	limit := conversation.ModelRequest{
		Messages:     []conversation.Message{{Text: "\n" + finalPrompt}, {Text: "问题"}},
		OutputSchema: chatOutput.schema(),
	}.EstimatedTokens()
	for _, delta := range []int{0, -1} {
		j := &testJournal{}
		budget := workingcontext.Budget{ContextWindowTokens: limit + 100 + delta, OutputTokens: 100, SummaryOutputTokens: 100}
		r := Runtime{
			Context: workingcontext.Manager{Store: j, Budget: budget},
			Tools:   toolsFunc(nil), MaxSteps: 1, RunTimeout: time.Second, ToolTimeout: time.Second,
			Model: modelFunc(func(_ context.Context, req conversation.ModelRequest) (conversation.Message, error) {
				if delta < 0 || req.EstimatedTokens() != limit {
					t.Fatal("预算边界错误")
				}
				return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Reply":"ok","Memories":[]}`}, nil
			})}
		_, err := r.RunChat(t.Context(), 1, "问题")
		if delta == 0 && err != nil || delta < 0 && !errors.Is(err, workingcontext.ErrBudgetExceeded) {
			t.Fatal(err)
		}
	}
}

// 工具回执已写入时，最终正文不合规只能停止，不能重放副作用。
func TestBadFinalAfterTools(t *testing.T) {
	j := &testJournal{}
	steps, executions := 0, 0
	r := Runtime{
		Context:  workingcontext.Manager{Store: j, Budget: workingcontext.DefaultBudget()},
		MaxSteps: 4, RunTimeout: time.Second, ToolTimeout: time.Second,
		Model: modelFunc(func(_ context.Context, req conversation.ModelRequest) (conversation.Message, error) {
			steps++
			if req.OutputSchema == nil || req.OutputSchema.Name != "chat_final" {
				t.Fatal("缺少聊天协议")
			}
			if steps == 1 {
				return conversation.Message{Kind: conversation.AssistantToolCalls, Text: "工具说明", ToolCalls: []conversation.ToolCall{{ID: "a"}}}, nil
			}
			return conversation.Message{Kind: conversation.AssistantFinal, Text: "无效正文"}, nil
		}),
		Tools: toolsFunc(func(context.Context, conversation.ToolCall) conversation.ToolResult {
			executions++
			return conversation.ToolResult{Status: conversation.Succeeded}
		}),
	}
	_, err := r.RunChat(t.Context(), 1, "执行")
	if !errors.Is(err, modeloutput.ErrInvalid) || steps != 2 || executions != 1 || len(j.messages) != 3 || len(j.memories) > 0 {
		t.Fatal(err, steps, executions)
	}
}
