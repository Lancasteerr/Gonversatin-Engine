package workingcontext

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
)

// RecentJournal 仅授予前台补缺权限，后台独立推进游标。
type RecentJournal interface {
	historyReader
	gapStore
	InterruptedRun(context.Context) ([]conversation.Message, error)
}

type memoryContextReader interface {
	Preferences(context.Context) ([]conversation.Preference, error)
	ActivePlans(context.Context, time.Time, int) ([]conversation.Plan, error)
}

// RecentMemory 指定近期消息覆盖范围以及各可选区块的预算。
type RecentMemory struct {
	WindowRuns       int
	ShortTermTokens  int
	PreferenceTokens int
	PlanTokens       int
	Fallback         shortterm.Fallback
}

type recentRun struct {
	journal  RecentJournal
	recovery []conversation.Message
	selected *historySelection
}

func (m Manager) openRecent(ctx context.Context, journal Journal) (*recentRun, error) {
	store, ok := journal.(RecentJournal)
	if !ok {
		return nil, errors.New("存储不支持按完整轮次读取历史")
	}
	interrupted, err := store.InterruptedRun(ctx)
	if err != nil {
		return nil, fmt.Errorf("加载中断工具记录: %w", err)
	}
	recovery, err := replayHistory(interrupted)
	if err != nil {
		return nil, err
	}
	return &recentRun{journal: store, recovery: recovery}, nil
}

func turnIDs(turns []conversation.Turn) []string {
	ids := make([]string, 0, len(turns))
	for _, turn := range turns {
		ids = append(ids, turn.RunID)
	}
	return ids
}

func (m Manager) runtimeTail(now time.Time) string {
	if m.RuntimeLocation == nil {
		return ""
	}
	return "运行时参考时间 " + now.In(m.RuntimeLocation).Format("2006-01-02 15:04 -0700 MST")
}

func (w *WorkingContext) memoryPrefix(ctx context.Context, now time.Time) ([]conversation.Message, error) {
	reader, ok := w.journal.(memoryContextReader)
	if !ok {
		return nil, nil
	}
	options := w.manager.Recent
	var result []conversation.Message
	if options.PreferenceTokens > 0 {
		preferences, err := reader.Preferences(ctx)
		if err != nil {
			return nil, fmt.Errorf("读取长期偏好: %w", err)
		}
		lines := make([]string, 0, len(preferences))
		for _, preference := range preferences {
			lines = append(lines, "• "+preference.Text)
		}
		result = appendContext(result, "用户偏好（供参考）", lines, options.PreferenceTokens)
	}
	if options.PlanTokens > 0 {
		plans, err := reader.ActivePlans(ctx, now, 12)
		if err != nil {
			return nil, fmt.Errorf("读取有效计划: %w", err)
		}
		lines := make([]string, 0, len(plans))
		for _, plan := range plans {
			lines = append(lines, "• "+plan.Text+"（到期 "+plan.ExpiresAt.UTC().Format(time.RFC3339)+"）")
		}
		result = appendContext(result, "有效计划（以此处状态为准）", lines, options.PlanTokens)
	}
	return result, nil
}
