package workingcontext

import (
	"context"
	"fmt"
	"time"

	"gonversatin/internal/conversation"
)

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

func (w *WorkingContext) memoryPrefix(ctx context.Context, now time.Time, remaining int) ([]conversation.Message, error) {
	tree, err := w.journal.Snapshot(ctx)
	if err != nil {
		return nil, fmt.Errorf("读取共享快照: %w", err)
	}
	// 快照始终有日期参照，不依赖可选的运行时时间尾注。
	location := w.manager.SnapshotLocation
	if location == nil {
		location = time.UTC
	}
	result := snapshotPrefix(tree, now.In(location), min(remaining, w.manager.Budget.inputLimit()/3))
	plans, err := w.journal.ActivePlans(ctx, now, 12)
	if err != nil {
		return nil, fmt.Errorf("读取有效计划: %w", err)
	}
	lines := make([]string, 0, len(plans))
	for _, plan := range plans {
		lines = append(lines, "• "+plan.Text+"（到期 "+plan.ExpiresAt.UTC().Format(time.RFC3339)+"）")
	}
	result = appendContext(result, "有效计划（以此处状态为准）", lines, 1200)
	return result, nil
}
