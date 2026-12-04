package workingcontext

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gonversatin/internal/conversation"
)

type testStore struct {
	history History
	saved   []SummaryState
	lastSeq int64
}

func (s *testStore) WithRun(_ context.Context, _ int64, run func(Journal) error) error {
	return run(s)
}

func (s *testStore) Load(context.Context) (History, error) { return s.history, nil }

func (s *testStore) Append(context.Context, conversation.Message) (int64, error) {
	s.lastSeq++
	return s.lastSeq, nil
}

func (s *testStore) SaveSummary(_ context.Context, state SummaryState) error {
	s.saved = append(s.saved, state)
	return nil
}

// 测试夹具包含中断 Run 的真实回执、缺失回执以及需要保留的最近一轮。
func interruptedHistory() *testStore {
	return &testStore{lastSeq: 5, history: History{Messages: []conversation.Message{
		{Seq: 1, RunID: "old", Kind: conversation.User, Text: strings.Repeat("旧请求", 100)},
		{Seq: 2, RunID: "old", Kind: conversation.AssistantToolCalls, ToolCalls: []conversation.ToolCall{
			{ID: "a", Name: "first", Pending: true}, {ID: "b", Name: "second", Pending: true},
		}},
		{Seq: 3, RunID: "old", Kind: conversation.ToolReceipt, Receipt: &conversation.Receipt{
			AssistantSeq: 2, CallID: "a", Source: conversation.FromTool, Status: conversation.Succeeded, Content: "真实回执",
		}},
		{Seq: 4, RunID: "recent", Kind: conversation.User, Text: "最近的用户问题"},
		{Seq: 5, RunID: "recent", Kind: conversation.AssistantFinal, Text: "最近的回答"},
	}}}
}

func compactTestBudget() Budget {
	return Budget{ContextWindowTokens: 4096, OutputTokens: 256, CompactThreshold: 600, CompactTarget: 420,
		KeepRecentRuns: 1, SummaryOutputTokens: 128}
}

func TestCompactInterruptedRun(t *testing.T) {
	store := interruptedHistory()
	manager := Manager{
		Store: store, SystemPrompt: "测试", Budget: compactTestBudget(),
		Summarize: func(_ context.Context, request conversation.ModelRequest) (conversation.Message, error) {
			transcript := request.Messages[1].Text
			if !strings.Contains(transcript, "真实回执") || !strings.Contains(transcript, "runtime_recovery") ||
				!strings.Contains(transcript, "上轮中断，未收到工具回执") || strings.Contains(transcript, "最近的用户问题") ||
				strings.Contains(transcript, "本轮消息") || request.MaxOutputTokens != 128 {
				t.Fatalf("摘要输入应覆盖旧 Run 的完整回执组: %q", transcript)
			}
			return conversation.Message{Kind: conversation.AssistantFinal, Text: "操作 b 的执行结果未确认。"}, nil
		},
	}
	err := manager.WithRun(t.Context(), 1, func(w *WorkingContext) error {
		if _, err := w.Append(t.Context(), conversation.Message{Kind: conversation.User, Text: "本轮消息"}); err != nil {
			return err
		}
		request, err := w.Prepare(t.Context(), nil)
		if err != nil {
			return err
		}
		messages := request.Messages
		if len(messages) != 5 || !strings.Contains(messages[1].Text, "执行结果未确认") ||
			messages[2].Seq != 4 || messages[3].Seq != 5 || messages[4].Seq != 6 {
			t.Fatalf("压缩后的摘要、历史原文、本轮消息未衔接: %+v", messages)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(store.saved) != 1 || store.saved[0].Version != 1 || store.saved[0].CompactedUntilSeq != 3 {
		t.Fatalf("游标应该指向旧轮最后一条真实消息: %+v", store.saved)
	}
}

func TestPrepareKeepsHistoryBelowThresholdOrAfterSummaryFailure(t *testing.T) {
	for _, tc := range []struct {
		name      string
		threshold int
		wantCalls int
	}{
		{"未触发阈值", 3000, 0}, {"摘要调用失败", 600, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := interruptedHistory()
			budget := compactTestBudget()
			budget.CompactThreshold = tc.threshold
			calls := 0
			manager := Manager{Store: store, Budget: budget, Summarize: func(context.Context, conversation.ModelRequest) (conversation.Message, error) {
				calls++
				return conversation.Message{}, errors.New("模拟摘要失败")
			}}
			err := manager.WithRun(t.Context(), 1, func(w *WorkingContext) error {
				request, err := w.Prepare(t.Context(), nil)
				if err == nil && (len(request.Messages) != 7 || request.Messages[1].Seq != 1 || w.summary.CompactedUntilSeq != 0) {
					t.Fatalf("应继续使用完整历史原文: %+v", request.Messages)
				}
				return err
			})
			if err != nil || calls != tc.wantCalls || len(store.saved) != 0 {
				t.Fatalf("摘要调用=%d，写入=%v，错误=%v", calls, store.saved, err)
			}
		})
	}
}
