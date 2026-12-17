package workingcontext

import (
	"context"
	"slices"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
)

// 页大小只影响数据库往返次数，不限制最终保留轮数。
const historyPageSize = 16
const summaryTitle = "近期对话概要（供参考）"

type historyReader interface {
	RunPage(context.Context, int64, int) ([]conversation.Turn, error)
	RawRuns(context.Context, []string) ([]conversation.Message, error)
	SummaryPage(context.Context, int64, int) ([]shortterm.Entry, error)
}

type rawRun struct {
	turn     conversation.Turn
	messages []conversation.Message
	cost     int
}

// 两个切片均按新到旧排列，收缩时从末尾移除完整轮次。
type historySelection struct {
	raw         []rawRun
	rawCost     int
	summaries   []shortterm.Entry
	summaryCost int
	// 未能放入的首条概要限定前台需要查找缺口的范围。
	after int64
}

func (h *historySelection) before() int64 {
	if len(h.raw) == 0 {
		return 0
	}
	return h.raw[len(h.raw)-1].turn.FinalSeq
}

// selectRaw 只接受连续后缀，整轮（含工具回执）放不下就停止。
func (h *historySelection) selectRaw(ctx context.Context, db historyReader, limit int) error {
	for h.rawCost < limit {
		turns, err := db.RunPage(ctx, h.before(), historyPageSize)
		if err != nil || len(turns) == 0 {
			return err
		}
		messages, err := db.RawRuns(ctx, turnIDs(turns))
		if err != nil {
			return err
		}
		ordered, err := replayHistory(messages)
		if err != nil {
			return err
		}
		byID := make(map[string][]conversation.Message, len(turns))
		for _, m := range ordered {
			byID[m.RunID] = append(byID[m.RunID], m)
		}
		for _, t := range turns {
			run := rawRun{turn: t, messages: byID[t.RunID]}
			for _, m := range run.messages {
				run.cost += m.EstimatedTokens()
			}
			if len(run.messages) == 0 || run.cost > limit-h.rawCost {
				return nil
			}
			h.raw = append(h.raw, run)
			h.rawCost += run.cost
		}
		if len(turns) < historyPageSize {
			break
		}
	}
	return nil
}

func summaryLine(e shortterm.Entry) string {
	return "• " + e.CompletedAt.UTC().Format("2006-01-02") + " " + e.Text
}

// 标题和消息封装只在第一条概要入选时计费。
func (h *historySelection) addSummary(e shortterm.Entry, limit int) bool {
	cost := len(summaryLine(e)) + 1
	if len(h.summaries) == 0 {
		cost += conversation.Message{Text: summaryTitle}.EstimatedTokens()
	}
	if cost > limit-h.summaryCost {
		h.after = e.FinalSeq
		return false
	}
	h.summaries = append(h.summaries, e)
	h.summaryCost += cost
	return true
}

func (h *historySelection) selectSummaries(ctx context.Context, db historyReader, total int) error {
	before := h.before()
	limit := total - h.rawCost
	for h.summaryCost < limit {
		page, err := db.SummaryPage(ctx, before, historyPageSize)
		if err != nil {
			return err
		}
		for _, entry := range page {
			if !h.addSummary(entry, limit) {
				return nil
			}
			before = entry.FinalSeq
		}
		if len(page) < historyPageSize {
			break
		}
	}
	if h.summaryCost == limit {
		h.after = before
	}
	return nil
}

// 仅在输出时恢复时间顺序，保持本轮缓存的顺序不变。
func (h *historySelection) messages() []conversation.Message {
	var lines []string
	for _, entry := range slices.Backward(h.summaries) {
		lines = append(lines, summaryLine(entry))
	}
	result := appendLines(nil, summaryTitle, lines)
	for _, run := range slices.Backward(h.raw) {
		result = append(result, run.messages...)
	}
	return result
}

// shrink 先淘汰旧概要。只有原文自身超出可用空间时才降级最旧的完整轮次。
func (h *historySelection) shrink(ctx context.Context, db gapStore, total int) error {
	if h.rawCost+h.summaryCost <= total {
		return nil
	}
	if h.rawCost <= total {
		entries := h.summaries
		h.summaries = nil
		h.summaryCost = 0
		for _, e := range entries {
			if !h.addSummary(e, total-h.rawCost) {
				break
			}
		}
		return nil
	}
	h.summaries = nil
	h.summaryCost = 0
	var removed []conversation.Turn
	for h.rawCost > total {
		i := len(h.raw) - 1
		removed = append(removed, h.raw[i].turn)
		h.rawCost -= h.raw[i].cost
		h.raw[i] = rawRun{}
		h.raw = h.raw[:i]
	}
	if h.rawCost == total {
		return nil
	}
	// 仅查询已移出的原文，绝不在工具循环中再次调用摘要模型。
	entries, err := db.ReadShortTerm(ctx, turnIDs(removed))
	if err != nil {
		return err
	}
	dates := make(map[string]time.Time, len(removed))
	for _, t := range removed {
		dates[t.RunID] = t.CompletedAt
	}
	for i := range entries {
		entries[i].CompletedAt = dates[entries[i].RunID]
	}
	h.mergeSummaries(entries, total-h.rawCost)
	return nil
}
