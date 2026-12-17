package workingcontext

import (
	"errors"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
)

// Observation 只记录数量、耗时和结果，避免把用户消息带入诊断日志。
type Observation struct {
	RawRuns             int
	ShortTermGaps       int
	SkippedGaps         int // 本次尝试后仍缺失的候选轮次。
	DreamingPending     int
	ReusableProvisional int
	TemporaryAttempted  bool
	TemporaryFailed     bool
	TemporaryDuration   time.Duration
	OverBudget          bool
}

func (w *WorkingContext) observeRecent(stats Observation, request conversation.ModelRequest, entries []shortterm.Entry, err error) {
	if w.manager.Observe == nil {
		return
	}
	for _, message := range request.Messages {
		if message.Kind == conversation.AssistantFinal && message.RunID != w.runID {
			if _, ok := w.recent.raw[message.RunID]; ok {
				stats.RawRuns++
			}
		}
	}
	stats.DreamingPending = len(w.recent.turns)
	for _, entry := range entries {
		if entry.Source == shortterm.DreamingSource {
			stats.DreamingPending--
		}
	}
	stats.OverBudget = errors.Is(err, ErrBudgetExceeded)
	w.manager.Observe(stats)
}
