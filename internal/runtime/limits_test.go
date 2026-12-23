package runtime

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/workingcontext"
)

func TestLimitedRuntimeRejectsPromptBeforeWriting(t *testing.T) {
	journal := &testJournal{}
	r := Runtime{
		Context: workingcontext.Manager{Store: journal, Budget: workingcontext.DefaultBudget()},
		Limits:  Limits{InputBytes: 8}, RunTimeout: time.Second, ToolTimeout: time.Second, MaxSteps: 2,
	}
	if _, err := r.RunChat(t.Context(), 1, "超过限额"); !errors.Is(err, ErrInputTooLarge) || len(journal.messages) != 0 {
		t.Fatalf("超限输入应拒绝在追加前: %v", err)
	}
}

func TestCappedToolReceiptPreservesExecutionStatus(t *testing.T) {
	journal := &testJournal{}
	calls := 0
	r := Runtime{
		Context: workingcontext.Manager{Store: journal, Budget: workingcontext.DefaultBudget()},
		Limits:  Limits{ToolResultBytes: 100, RunTokens: 512}, RunTimeout: time.Second, ToolTimeout: time.Second, MaxSteps: 2,
		Model: modelFunc(func(_ context.Context, req conversation.ModelRequest) (conversation.Message, error) {
			calls++
			if calls == 1 {
				return conversation.Message{Kind: conversation.AssistantToolCalls, ToolCalls: []conversation.ToolCall{{ID: "write"}}}, nil
			}
			receipt := req.Messages[len(req.Messages)-1].Receipt
			if receipt == nil || !receipt.ResultTooLarge || receipt.Status != conversation.Succeeded ||
				!strings.Contains(receipt.Content, "结果过大") || len(receipt.Content) > 100 {
				t.Fatalf("结果过大不得改变真实执行状态: %+v", receipt)
			}
			return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Reply":"写入完成，结果正文超限","Memories":[]}`}, nil
		}),
		Tools: toolsFunc(func(context.Context, conversation.ToolCall) conversation.ToolResult {
			return conversation.ToolResult{Status: conversation.Succeeded, Content: strings.Repeat("大", 100)}
		}),
	}
	if _, err := r.RunChat(t.Context(), 1, "执行"); err != nil || calls != 2 {
		t.Fatalf("有界错误回执应允许后续推理: %v %d", err, calls)
	}
}
