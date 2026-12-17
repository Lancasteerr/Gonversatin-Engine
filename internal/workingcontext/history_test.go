package workingcontext

import (
	"context"
	"strings"
	"testing"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
)

// 模拟一页内包含一个超长轮次和更早的短消息。
type historyFixture struct{ historyReader }

func (historyFixture) RunPage(context.Context, int64, int) ([]conversation.Turn, error) {
	return []conversation.Turn{{RunID: "3", FinalSeq: 6}, {RunID: "2", FinalSeq: 4}, {RunID: "1", FinalSeq: 2}}, nil
}
func (historyFixture) RawRuns(context.Context, []string) ([]conversation.Message, error) {
	return []conversation.Message{{RunID: "1", Kind: conversation.AssistantFinal}, {RunID: "2", Kind: conversation.AssistantFinal, Text: strings.Repeat("x", 500)}, {RunID: "3", Kind: conversation.AssistantFinal, Text: "last"}}, nil
}
func (historyFixture) SummaryPage(_ context.Context, before int64, _ int) ([]shortterm.Entry, error) {
	return []shortterm.Entry{{FinalSeq: before - 2, Text: "older"}}, nil
}
func TestOneWayHistoryBudget(t *testing.T) {
	var h historySelection
	db := historyFixture{}
	if err := h.selectRaw(t.Context(), db, 90); err != nil {
		t.Fatal(err)
	}
	if h.before() != 6 || h.rawCost != 20 {
		t.Fatalf("原文越过长轮次 %+v", h)
	}
	// 原始概要份额为 60，需借用空余原文空间才能放入标题及条目。
	if err := h.selectSummaries(t.Context(), db, 150); err != nil {
		t.Fatal(err)
	}
	ms := h.messages()
	if len(ms) != 2 || ms[0].EstimatedTokens() != h.summaryCost || h.summaryCost <= 60 || ms[1].Text != "last" {
		t.Fatal(ms)
	}
	var exact historySelection
	if exact.addSummary(h.summaries[0], h.summaryCost-1) || !exact.addSummary(h.summaries[0], h.summaryCost) {
		t.Fatal("概要边界错误")
	}
}

// 缺口未补齐时仍能使用早期概要，补齐后优先保留更新的条目。
func TestSummaryGap(t *testing.T) {
	var h historySelection
	for _, seq := range []int64{5, 4, 2, 1} {
		h.addSummary(shortterm.Entry{FinalSeq: seq, Text: "x"}, 500)
	}
	limit := h.summaryCost
	h.mergeSummaries(nil, limit)
	if len(h.summaries) != 4 || h.summaries[3].FinalSeq != 1 {
		t.Fatal(h.summaries)
	}
	h.mergeSummaries([]shortterm.Entry{{FinalSeq: 3, Text: "x"}}, limit)
	if h.summaryCost != limit || len(h.summaries) != 4 || h.summaries[2].FinalSeq != 3 || h.summaries[3].FinalSeq != 2 {
		t.Fatal(h.summaries)
	}
}
