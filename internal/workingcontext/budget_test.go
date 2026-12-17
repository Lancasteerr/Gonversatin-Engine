package workingcontext

import "testing"

// 覆盖奇数窗口以及当前轮挤压历史空间的边界。
func TestHistoryLimits(t *testing.T) {
	for _, c := range []struct{ window, available, total, raw int }{
		{32768, 30000, 16384, 9830},
		{131072, 100000, 65536, 39321},
		{101, 50, 50, 30},
		{101, 29, 29, 29},
		{101, 0, 0, 0},
		{101, -1, 0, 0},
	} {
		total, raw := (Budget{ContextWindowTokens: c.window}).historyLimits(c.available)
		if total != c.total || raw != c.raw {
			t.Errorf("%+v: got %d/%d", c, total, raw)
		}
	}
}
