package dreaming

import (
	"context"
	"fmt"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
)

// ShortTermStore 只供后台发布。前台的补写接口不包含进度变更。
type ShortTermStore interface {
	ShortTermBatch(context.Context, int64, int, int) (shortterm.Progress, []conversation.Turn, error)
	PublishShortTerm(context.Context, int64, shortterm.Progress, int, []shortterm.Entry) (bool, error)
}

type ShortTerm struct {
	Store      ShortTermStore
	Summarizer shortterm.Summarizer
	WindowRuns int
	BatchRuns  int
}

// Run 处理一个会话的一批原文。并发作业以数据库的发布结果为准。
func (job ShortTerm) Run(ctx context.Context, id int64) (bool, error) {
	previous, turns, err := job.Store.ShortTermBatch(ctx, id, job.WindowRuns, job.BatchRuns)
	if err != nil || len(turns) == 0 {
		return false, err
	}
	entries, err := job.Summarizer.Generate(ctx, turns)
	if err != nil {
		return false, fmt.Errorf("整理短期概要: %w", err)
	}
	return job.Store.PublishShortTerm(ctx, id, previous, job.WindowRuns, entries)
}
