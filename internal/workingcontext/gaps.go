package workingcontext

import (
	"cmp"
	"context"
	"slices"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
)

type gapStore interface {
	shortterm.ProvisionalWriter
	MissingTurns(context.Context, int64, int64, int) ([]conversation.Turn, error)
	ReadShortTerm(context.Context, []string) ([]shortterm.Entry, error)
}

// fillGaps 只在初次规划历史时调用。缺口与已有概要独立读取，补齐失败不影响更早的记录。
func (h *historySelection) fillGaps(ctx context.Context, db gapStore, f shortterm.Fallback, total int, stats *Observation) error {
	limit := total - h.rawCost
	minimum := conversation.Message{Text: summaryTitle}.EstimatedTokens() + 1 + len(summaryLine(shortterm.Entry{Text: "x"}))
	if limit < minimum || f.Summarizer.Complete == nil {
		return nil
	}
	gaps, err := db.MissingTurns(ctx, h.after, h.before(), f.MaxRuns)
	if err != nil || len(gaps) == 0 {
		return err
	}
	stats.ShortTermGaps = len(gaps)
	stats.SkippedGaps = len(gaps)
	stats.TemporaryAttempted = true
	start := time.Now()
	err = f.Fill(ctx, db, gaps)
	stats.TemporaryDuration = time.Since(start)
	stats.TemporaryFailed = err != nil
	if ctx.Err() != nil {
		return ctx.Err()
	}
	// 即使前台失败，后台也可能已发布同一轮的正式概要。
	entries, err := db.ReadShortTerm(ctx, turnIDs(gaps))
	if err != nil {
		return ctx.Err()
	}
	for i := range entries {
		for _, t := range gaps {
			if entries[i].RunID == t.RunID {
				entries[i].CompletedAt = t.CompletedAt
				break
			}
		}
	}
	stats.SkippedGaps -= len(entries)
	h.mergeSummaries(entries, limit)
	return nil
}

// 重新按完成序号取前缀，补入的近期概要可挤出较旧条目。
func (h *historySelection) mergeSummaries(entries []shortterm.Entry, limit int) {
	if len(entries) == 0 {
		return
	}
	all := slices.Concat(h.summaries, entries)
	slices.SortFunc(all, func(a, b shortterm.Entry) int { return cmp.Compare(b.FinalSeq, a.FinalSeq) })
	h.summaries = nil
	h.summaryCost = 0
	for _, e := range all {
		if !h.addSummary(e, limit) {
			break
		}
	}
}
