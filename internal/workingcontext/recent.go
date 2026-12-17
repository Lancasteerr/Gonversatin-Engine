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

func (w *WorkingContext) memoryPrefix(ctx context.Context, now time.Time) ([]conversation.Message, error) {
	var result []conversation.Message
	// 偏好与计划独立限额，不占用历史额度。
	preferences, err := w.journal.Preferences(ctx)
	if err != nil {
		return nil, fmt.Errorf("读取长期偏好: %w", err)
	}
	lines := make([]string, 0, len(preferences))
	for _, preference := range preferences {
		lines = append(lines, "• "+preference.Text)
	}
	result = appendContext(result, "用户偏好（供参考）", lines, 2400)
	plans, err := w.journal.ActivePlans(ctx, now, 12)
	if err != nil {
		return nil, fmt.Errorf("读取有效计划: %w", err)
	}
	lines = make([]string, 0, len(plans))
	for _, plan := range plans {
		lines = append(lines, "• "+plan.Text+"（到期 "+plan.ExpiresAt.UTC().Format(time.RFC3339)+"）")
	}
	result = appendContext(result, "有效计划（以此处状态为准）", lines, 1200)
	return result, nil
}
