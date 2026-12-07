package workingcontext

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
)

const rawFallbackRuns = 2

// RecentJournal 是新窗口用的前台接口，只有临时概要写入能力。
type RecentJournal interface {
	RecentTurns(context.Context, int) ([]conversation.Turn, error)
	RawRuns(context.Context, []string) ([]conversation.Message, error)
	InterruptedRun(context.Context) ([]conversation.Message, error)
	ReadShortTerm(context.Context, []string) ([]shortterm.Entry, error)
	shortterm.ProvisionalWriter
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
	journal   RecentJournal
	turns     []conversation.Turn
	raw       map[string][]conversation.Message
	recovery  []conversation.Message
	attempted bool
}

func (m Manager) openRecent(ctx context.Context, journal Journal) (*recentRun, error) {
	store, ok := journal.(RecentJournal)
	if !ok {
		return nil, errors.New("存储不支持按完整轮次读取历史")
	}
	window := m.Recent.WindowRuns
	if window < max(1, m.Budget.KeepRecentRuns) || m.Recent.ShortTermTokens <= 0 {
		return nil, errors.New("短期窗口必须容纳近期原文轮数且预算为正数")
	}
	turns, err := store.RecentTurns(ctx, window)
	if err != nil {
		return nil, fmt.Errorf("加载近期轮次: %w", err)
	}
	rawIDS := turnIDs(turns[max(0, len(turns)-m.Budget.KeepRecentRuns-rawFallbackRuns):])
	messages, err := store.RawRuns(ctx, rawIDS)
	if err != nil {
		return nil, fmt.Errorf("加载近期原文: %w", err)
	}
	ordered, err := replayHistory(messages)
	if err != nil {
		return nil, err
	}
	raw := make(map[string][]conversation.Message, len(rawIDS))
	for _, message := range ordered {
		raw[message.RunID] = append(raw[message.RunID], message)
	}
	interrupted, err := store.InterruptedRun(ctx)
	if err != nil {
		return nil, fmt.Errorf("加载中断工具记录: %w", err)
	}
	recovery, err := replayHistory(interrupted)
	if err != nil {
		return nil, err
	}
	return &recentRun{journal: store, turns: turns, raw: raw, recovery: recovery}, nil
}

func turnIDs(turns []conversation.Turn) []string {
	ids := make([]string, 0, len(turns))
	for _, turn := range turns {
		ids = append(ids, turn.RunID)
	}
	return ids
}

func (w *WorkingContext) prepareRecent(ctx context.Context, tools []conversation.ToolDefinition) (request conversation.ModelRequest, err error) {
	r := w.recent
	ids := turnIDs(r.turns)
	entries, err := r.journal.ReadShortTerm(ctx, ids)
	if err != nil {
		return conversation.ModelRequest{}, fmt.Errorf("读取短期概要: %w", err)
	}
	var stats Observation
	if w.manager.Observe != nil {
		for _, entry := range entries {
			if entry.Source == shortterm.ProvisionalSource {
				stats.ReusableProvisional++
			}
		}
		defer func() { w.observeRecent(stats, request, entries, err) }()
	}
	now := time.Now()
	prefix, err := w.memoryPrefix(ctx, now)
	if err != nil {
		return conversation.ModelRequest{}, err
	}
	options := w.manager.Recent
	tail := w.manager.runtimeTail(now)
	request, gaps, err := w.assembleRecent(tools, tail, prefix, entries, false)
	stats.ShortTermGaps = len(gaps)
	if err != nil || len(gaps) == 0 {
		return request, err
	}
	fallback := options.Fallback
	if !r.attempted && fallback.Summarizer.Complete != nil && fallback.MaxRuns > 0 && fallback.Timeout > 0 {
		r.attempted = true
		stats.TemporaryAttempted = true
		start := time.Now()
		// 摘要模型和临时写入失败时，使用组装前已经读取到的数据继续。
		fallbackErr := fallback.Fill(ctx, r.journal, options.WindowRuns, gaps)
		stats.TemporaryDuration = time.Since(start)
		stats.TemporaryFailed = fallbackErr != nil
		if fallbackErr == nil {
			if latest, err := r.journal.ReadShortTerm(ctx, ids); err == nil {
				entries = latest
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return conversation.ModelRequest{}, err
	}
	request, _, err = w.assembleRecent(tools, tail, prefix, entries, true)
	return request, err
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
