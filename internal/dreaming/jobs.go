package dreaming

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
	"gonversatin/internal/workingcontext"
)

const (
	DefaultLimit = 32
	DefaultBatch = 8
	jobTimeout   = 90 * time.Second
)

// Store 汇总两个作业所需的持久化操作，单次和常驻入口共用。
type Store interface {
	ShortTermStore
	SnapshotStore
	PendingConversations(context.Context, int) ([]int64, error)
	ResolveConversation(context.Context, int64) (int64, error)
}

// Jobs 只执行一批，调度频率由调用方决定。启动后各字段保持只读。
type Jobs struct {
	store    Store
	short    ShortTerm
	snapshot DreamRun

	Conversation int64
	Limit        int
	Logf         func(string, ...any)
}

// NewJobs 复用已有的模型调用和窗口配置，两个任务分别预留自己的输出预算。
func NewJobs(store Store, complete func(context.Context, conversation.ModelRequest) (conversation.Message, error),
	budget workingcontext.Budget, location *time.Location, batch int) Jobs {
	return Jobs{
		store: store, Limit: DefaultLimit,
		short: ShortTerm{
			Store: store, BatchRuns: batch,
			Summarizer: shortterm.Summarizer{
				Complete: complete, InputTokens: budget.ContextWindowTokens - budget.SummaryOutputTokens,
				OutputTokens: budget.SummaryOutputTokens, EntryBytes: shortterm.DefaultEntryBytes,
			},
		},
		snapshot: DreamRun{
			Store: store, Complete: complete, BatchSize: batch, MaxSteps: 12, Location: location,
			InputTokens: budget.ContextWindowTokens - budget.OutputTokens, OutputTokens: budget.OutputTokens,
		},
	}
}

func (j Jobs) conversations(ctx context.Context) ([]int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if j.Conversation == 0 {
		return j.store.PendingConversations(ctx, j.Limit)
	}
	if _, err := j.store.ResolveConversation(ctx, j.Conversation); err != nil {
		return nil, err
	}
	return []int64{j.Conversation}, nil
}

// RunShortTerm 逐会话设置超时，单个会话失败仍继续处理其余会话。
func (j Jobs) RunShortTerm(ctx context.Context) error {
	ids, err := j.conversations(ctx)
	if err != nil {
		return err
	}
	var failures []error
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return errors.Join(append(failures, err)...)
		}
		jobCtx, cancel := context.WithTimeout(ctx, jobTimeout)
		changed, err := j.short.Run(jobCtx, id)
		cancel()
		if err != nil {
			failures = append(failures, fmt.Errorf("会话 %d short-term: %w", id, err))
		} else if changed && j.Logf != nil {
			j.Logf("会话 %d 已发布 short-term", id)
		}
	}
	return errors.Join(failures...)
}

// RunSnapshot 共享快照按全局游标处理，空批次不输出日志。
func (j Jobs) RunSnapshot(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, jobTimeout)
	defer cancel()
	changed, err := j.snapshot.Run(ctx)
	if changed && err == nil && j.Logf != nil {
		j.Logf("已发布共享快照整理进度")
	}
	return err
}
