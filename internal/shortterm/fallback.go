package shortterm

import (
	"context"
	"slices"
	"time"

	"gonversatin/internal/conversation"
)

// ProvisionalWriter 只允许补写缺行，前台服务看不到后台发布和游标接口。
type ProvisionalWriter interface {
	SaveProvisional(context.Context, int, []Entry) error
}

// Fallback 在对话侧有界填补最近的缺口。
type Fallback struct {
	Summarizer Summarizer
	Timeout    time.Duration
	MaxRuns    int
}

func (f Fallback) Fill(ctx context.Context, store ProvisionalWriter, window int, gaps []conversation.Turn) error {
	// 缺口按历史时间升序传入，优先把最新的放进这个有界模型请求。
	batch := slices.Clone(gaps[max(0, len(gaps)-f.MaxRuns):])
	slices.Reverse(batch)
	bounded, cancel := context.WithTimeout(ctx, f.Timeout)
	defer cancel()
	entries, err := f.Summarizer.Generate(bounded, batch)
	if err != nil || len(entries) == 0 {
		return err
	}
	// 固定写入顺序，与 Dreaming 取行顺序相同。
	slices.Reverse(entries)
	writeCtx, stopWrite := context.WithTimeout(ctx, 2*time.Second)
	defer stopWrite()
	return store.SaveProvisional(writeCtx, window, entries)
}
