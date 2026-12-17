package workingcontext

import (
	"errors"
	"time"

	"gonversatin/internal/shortterm"
)

// Observation 只记录数量、耗时和结果，避免把用户消息带入诊断日志。
type Observation struct {
	RawRuns                  int
	ShortTermGaps            int
	SkippedGaps              int // 本次尝试后仍缺失的候选轮次。
	RawTokens, SummaryTokens int
	ReusableProvisional      int
	TemporaryAttempted       bool
	TemporaryFailed          bool
	TemporaryDuration        time.Duration
	OverBudget               bool
}

func (w *WorkingContext) observeRecent(stats Observation, err error) {
	if h := w.recent.selected; h != nil {
		stats.RawRuns = len(h.raw)
		stats.RawTokens = h.rawCost
		stats.SummaryTokens = h.summaryCost
		for _, e := range h.summaries {
			if e.Source == shortterm.ProvisionalSource {
				stats.ReusableProvisional++
			}
		}
	}
	stats.OverBudget = errors.Is(err, ErrBudgetExceeded)
	w.manager.Observe(stats)
}
