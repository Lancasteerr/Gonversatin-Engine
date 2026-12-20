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

func (w *WorkingContext) loadSnapshotPrefix(ctx context.Context, now time.Time, remaining int) ([]conversation.Message, error) {
	tree, err := w.journal.Snapshot(ctx)
	if err != nil {
		return nil, fmt.Errorf("读取共享快照: %w", err)
	}
	// 快照始终有日期参照，不依赖可选的运行时时间尾注。
	location := w.manager.SnapshotLocation
	if location == nil {
		location = time.UTC
	}
	return snapshotPrefix(tree, now.In(location), min(remaining, w.manager.Budget.inputLimit()/3)), nil
}
