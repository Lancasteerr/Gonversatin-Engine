package workingcontext

import (
	"context"
	"strings"
	"testing"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
)

// 模拟一页内包含一个超长轮次和更早的短消息。
type historyFixture struct{}

func (historyFixture) RunPage(context.Context, int64, int) ([]conversation.Turn, error) {
	return []conversation.Turn{{RunID: "3", FinalSeq: 6}, {RunID: "2", FinalSeq: 4}, {RunID: "1", FinalSeq: 2}}, nil
}

func (historyFixture) RawRuns(context.Context, []string) ([]conversation.Message, error) {
	return []conversation.Message{
		{RunID: "1", Kind: conversation.AssistantFinal},
		{RunID: "2", Kind: conversation.AssistantFinal, Text: strings.Repeat("x", 500)},
		{RunID: "3", Kind: conversation.AssistantFinal, Text: "last"},
	}, nil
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

// 验证 32K 窗口示例及原文降级，已有概要不能与其原文同时入选。
func TestHistoryShrink(t *testing.T) {
	db := shrinkFixture{}
	h := historySelection{raw: []rawRun{
		{turn: conversation.Turn{RunID: "new", FinalSeq: 4}, cost: 5000},
		{turn: conversation.Turn{RunID: "old", FinalSeq: 2}, cost: 3000},
	}, rawCost: 8000}
	for i := 0; i < 80; i++ {
		if !h.addSummary(shortterm.Entry{Text: strings.Repeat("x", 90)}, 16384-h.rawCost) {
			break
		}
	}
	if h.summaryCost > 8384 || h.summaryCost < 8200 {
		t.Fatal(h.summaryCost)
	}
	if err := h.shrink(t.Context(), db, 9000); err != nil || h.summaryCost > 1000 || h.rawCost != 8000 {
		t.Fatal(h, err)
	}
	if err := h.shrink(t.Context(), db, 6000); err != nil || h.rawCost != 5000 || len(h.summaries) != 1 || h.summaries[0].RunID != "old" {
		t.Fatal(h, err)
	}
}

type shrinkFixture struct{ gapStore }

func (shrinkFixture) ReadShortTerm(_ context.Context, ids []string) ([]shortterm.Entry, error) {
	return []shortterm.Entry{{RunID: ids[0], FinalSeq: 2, Text: "已降级"}}, nil
}
