package runtime

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/workingcontext"
)

type modelFunc func(context.Context, conversation.ModelRequest) (conversation.Message, error)

func (f modelFunc) Complete(ctx context.Context, request conversation.ModelRequest) (conversation.Message, error) {
	return f(ctx, request)
}

type toolsFunc func(context.Context, conversation.ToolCall) conversation.ToolResult

func (toolsFunc) Definitions() []conversation.ToolDefinition { return nil }

func (f toolsFunc) Execute(ctx context.Context, call conversation.ToolCall) conversation.ToolResult {
	return f(ctx, call)
}

// testJournal 记录提交和故障注入的顺序，以验证工具副作用发生的前提。
type testJournal struct {
	messages []conversation.Message
	failKind conversation.Kind
}

func (j *testJournal) WithRun(_ context.Context, _ int64, fn func(workingcontext.Journal) error) error {
	return fn(j)
}

func (j *testJournal) Load(context.Context) ([]conversation.Message, error) { return j.messages, nil }

func (j *testJournal) Append(_ context.Context, m conversation.Message) (int64, error) {
	if m.Kind == j.failKind {
		return 0, errors.New("模拟消息提交失败")
	}
	m.Seq = int64(len(j.messages)) + 1
	j.messages = append(j.messages, m)
	return m.Seq, nil
}

func TestRunCommitsBatchBeforeDispatch(t *testing.T) {
	for _, tc := range []struct {
		name     string
		failKind conversation.Kind
		maxSteps int
		want     []string
	}{
		{name: "顺序完成", maxSteps: 2, want: []string{"a", "b"}},
		{name: "批次提交失败", failKind: conversation.AssistantToolCalls, maxSteps: 2},
		{name: "回执提交失败", failKind: conversation.ToolReceipt, maxSteps: 2, want: []string{"a"}},
		{name: "步数用尽", maxSteps: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			journal := &testJournal{failKind: tc.failKind}
			var executed []string
			steps := 0
			r := Runtime{
				Context: workingcontext.Manager{Store: journal}, RunTimeout: time.Second, ToolTimeout: time.Second, MaxSteps: tc.maxSteps,
				Model: modelFunc(func(_ context.Context, request conversation.ModelRequest) (conversation.Message, error) {
					steps++
					if steps == 1 {
						return conversation.Message{Kind: conversation.AssistantToolCalls, ToolCalls: []conversation.ToolCall{{ID: "a"}, {ID: "b"}}}, nil
					}
					last := request.Messages[len(request.Messages)-2:]
					if last[0].Receipt == nil || last[0].Receipt.CallID != "a" || last[1].Receipt == nil || last[1].Receipt.CallID != "b" {
						t.Fatalf("模型收到未配对的工具回执: %+v", last)
					}
					return conversation.Message{Kind: conversation.AssistantFinal, Text: "完成"}, nil
				}),
				Tools: toolsFunc(func(_ context.Context, call conversation.ToolCall) conversation.ToolResult {
					if len(journal.messages) < 2 || !journal.messages[1].ToolCalls[0].Pending || !journal.messages[1].ToolCalls[1].Pending {
						t.Error("工具在整个 pending 批次提交前执行")
					}
					executed = append(executed, call.ID)
					return conversation.ToolResult{Status: conversation.Succeeded, Content: "完成"}
				}),
			}
			answer, err := r.Run(t.Context(), 1, "测试")
			wantSuccess := tc.failKind == "" && tc.maxSteps == 2
			if !reflect.DeepEqual(executed, tc.want) || (err == nil) != wantSuccess || (wantSuccess && answer != "完成") {
				t.Fatalf("执行=%v, 回答=%q, 错误=%v", executed, answer, err)
			}
		})
	}
}

func TestDirectAnswer(t *testing.T) {
	journal := &testJournal{}
	r := Runtime{
		Context: workingcontext.Manager{Store: journal}, RunTimeout: time.Second, ToolTimeout: time.Second, MaxSteps: 1,
		Model: modelFunc(func(context.Context, conversation.ModelRequest) (conversation.Message, error) {
			return conversation.Message{Kind: conversation.AssistantFinal, Text: "直接回答"}, nil
		}),
		Tools: toolsFunc(func(context.Context, conversation.ToolCall) conversation.ToolResult {
			t.Error("直接回答不应执行工具")
			return conversation.ToolResult{}
		}),
	}
	answer, err := r.Run(t.Context(), 1, "用户消息")
	if err != nil || answer != "直接回答" || len(journal.messages) != 2 || journal.messages[1].Kind != conversation.AssistantFinal {
		t.Fatalf("最终回复必须先落库: %q, %v", answer, err)
	}
}
