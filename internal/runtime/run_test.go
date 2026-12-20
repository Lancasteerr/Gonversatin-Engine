package runtime

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
	"gonversatin/internal/snapshot"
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
	memories []string
}

func (j *testJournal) WithRun(_ context.Context, _ int64, fn func(workingcontext.Journal) error) error {
	return fn(j)
}

// 单轮执行测试不提供历史数据。
func (*testJournal) InterruptedRun(context.Context) ([]conversation.Message, error) { return nil, nil }
func (*testJournal) RunPage(context.Context, int64, int) ([]conversation.Turn, error) {
	return nil, nil
}
func (*testJournal) SummaryPage(context.Context, int64, int) ([]shortterm.Entry, error) {
	return nil, nil
}
func (*testJournal) RawRuns(context.Context, []string) ([]conversation.Message, error) {
	return nil, nil
}
func (*testJournal) ReadShortTerm(context.Context, []string) ([]shortterm.Entry, error) {
	return nil, nil
}
func (*testJournal) MissingTurns(context.Context, int64, int64, int) ([]conversation.Turn, error) {
	return nil, nil
}
func (*testJournal) SaveProvisional(context.Context, []shortterm.Entry) error { return nil }
func (*testJournal) Snapshot(context.Context) (snapshot.Tree, error)          { return nil, nil }
func (*testJournal) ActivePlans(context.Context, time.Time, int) ([]conversation.Plan, error) {
	return nil, nil
}

func (j *testJournal) Finish(ctx context.Context, m conversation.Message, seq int64, memories []string) (int64, error) {
	if seq != 1 {
		return 0, errors.New("来源序号错误")
	}
	j.memories = memories
	return j.Append(ctx, m)
}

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
				Context:    workingcontext.Manager{Store: journal, Budget: workingcontext.DefaultBudget()},
				RunTimeout: time.Second, ToolTimeout: time.Second, MaxSteps: tc.maxSteps,
				Model: modelFunc(func(_ context.Context, request conversation.ModelRequest) (conversation.Message, error) {
					steps++
					if steps == 1 {
						return conversation.Message{Kind: conversation.AssistantToolCalls, ToolCalls: []conversation.ToolCall{{ID: "a"}, {ID: "b"}}}, nil
					}
					last := request.Messages[len(request.Messages)-2:]
					if last[0].Receipt == nil || last[0].Receipt.CallID != "a" || last[1].Receipt == nil || last[1].Receipt.CallID != "b" {
						t.Fatalf("模型收到未配对的工具回执: %+v", last)
					}
					return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Reply":"完成","Memories":["项目已完成"]}`}, nil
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
			if !reflect.DeepEqual(executed, tc.want) || (err == nil) != wantSuccess || wantSuccess && (answer != "完成" || len(journal.memories) != 1 || journal.messages[len(journal.messages)-1].Text != "完成") {
				t.Fatalf("执行=%v, 回答=%q, 错误=%v", executed, answer, err)
			}
		})
	}
}

func TestDirectAnswer(t *testing.T) {
	journal := &testJournal{}
	r := Runtime{
		Context:    workingcontext.Manager{Store: journal, Budget: workingcontext.DefaultBudget()},
		RunTimeout: time.Second, ToolTimeout: time.Second, MaxSteps: 1,
		Model: modelFunc(func(context.Context, conversation.ModelRequest) (conversation.Message, error) {
			return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Reply":"直接回答","Memories":[]}`}, nil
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

func TestToolTimeoutIsRecordedAsUnconfirmed(t *testing.T) {
	journal := &testJournal{}
	steps := 0
	r := Runtime{
		Context:    workingcontext.Manager{Store: journal, Budget: workingcontext.DefaultBudget()},
		RunTimeout: 2 * time.Second, ToolTimeout: 10 * time.Millisecond, MaxSteps: 2,
		Model: modelFunc(func(_ context.Context, request conversation.ModelRequest) (conversation.Message, error) {
			steps++
			if steps == 1 {
				return conversation.Message{Kind: conversation.AssistantToolCalls, ToolCalls: []conversation.ToolCall{{ID: "a"}}}, nil
			}
			receipt := request.Messages[len(request.Messages)-1].Receipt
			if receipt == nil || receipt.CallID != "a" || receipt.Source != conversation.FromRuntime || receipt.Status != conversation.Unconfirmed {
				t.Fatalf("模型未收到已保存的超时说明: %+v", receipt)
			}
			return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Reply":"结果未确认","Memories":[]}`}, nil
		}),
		Tools: toolsFunc(func(ctx context.Context, _ conversation.ToolCall) conversation.ToolResult {
			<-ctx.Done()
			return conversation.ToolResult{Status: conversation.Unconfirmed, Content: "等待超时，执行结果未确认"}
		}),
	}
	if _, err := r.Run(t.Context(), 1, "测试超时"); err != nil || steps != 2 || len(journal.messages) != 4 {
		t.Fatalf("应保存超时回执并继续推理，调用=%d，错误=%v", steps, err)
	}
}

func TestOversizedToolResultStopsBeforeNextModelCall(t *testing.T) {
	journal := &testJournal{}
	steps := 0
	content := strings.Repeat("原始结果", 400)
	budget := workingcontext.Budget{ContextWindowTokens: 1024, OutputTokens: 100, SummaryOutputTokens: 100}
	r := Runtime{
		Context:    workingcontext.Manager{Store: journal, Budget: budget},
		RunTimeout: time.Second, ToolTimeout: time.Second, MaxSteps: 2,
		Model: modelFunc(func(context.Context, conversation.ModelRequest) (conversation.Message, error) {
			steps++
			return conversation.Message{Kind: conversation.AssistantToolCalls, ToolCalls: []conversation.ToolCall{{ID: "large"}}}, nil
		}),
		Tools: toolsFunc(func(context.Context, conversation.ToolCall) conversation.ToolResult {
			return conversation.ToolResult{Status: conversation.Succeeded, Content: content}
		}),
	}
	_, err := r.Run(t.Context(), 1, "测试大回执")
	if !errors.Is(err, workingcontext.ErrBudgetExceeded) || steps != 1 || len(journal.messages) != 3 ||
		journal.messages[2].Receipt == nil || journal.messages[2].Receipt.Content != content {
		t.Fatalf("超限后应保留完整回执并终止，调用=%d，错误=%v", steps, err)
	}
}

// 采集异常仍然只交付一次回复，且不重试模型。
func TestBadMemoriesKeepReply(t *testing.T) {
	j := &testJournal{}
	var calls, failures int
	r := Runtime{Context: workingcontext.Manager{Store: j, Budget: workingcontext.DefaultBudget()}, RunTimeout: time.Second, ToolTimeout: time.Second, MaxSteps: 2,
		Tools: toolsFunc(nil), CaptureFailed: func() { failures++ },
		Model: modelFunc(func(_ context.Context, req conversation.ModelRequest) (conversation.Message, error) {
			calls++
			if !strings.Contains(req.Messages[0].Text, finalPrompt) {
				t.Fatal("缺少最终协议")
			}
			return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Reply":"收到","Memories":["私密",1]}`}, nil
		})}
	reply, err := r.Run(t.Context(), 1, "测试")
	if err != nil || reply != "收到" || calls != 1 || failures != 1 || len(j.memories) != 0 || len(j.messages) != 2 || j.messages[1].Text != reply {
		t.Fatalf("采集降级失败 %v", err)
	}
}
