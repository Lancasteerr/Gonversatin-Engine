package workingcontext

import (
	"strings"
	"testing"
	"time"

	"gonversatin/internal/snapshot"
)

// 即使没有时间尾注，日期已过的事项也要提供参照，不能把日期当成完成证明。
func TestSnapshotBudgetAndDate(t *testing.T) {
	now := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	tree := snapshot.Tree{
		{ID: "hidden-id", Title: strings.Repeat("大", 300), Children: snapshot.Tree{{Title: "孤立子节点"}}},
		{ID: "other-id", Title: "面试", Status: "planned", Time: &snapshot.Period{Start: "2026-12-22", End: "2026-12-22"}},
	}
	prefix := snapshotPrefix(tree, now, 300)
	if len(prefix) != 1 || prefix[0].EstimatedTokens() > 300 {
		t.Fatal(prefix)
	}
	text := prefix[0].Text
	for _, want := range []string{"2026-12-23", "2026-12-22", "日期已过", "planned"} {
		if !strings.Contains(text, want) {
			t.Fatal(text)
		}
	}
	for _, hidden := range []string{"completed", "孤立子节点", "other-id"} {
		if strings.Contains(text, hidden) {
			t.Fatal(text)
		}
	}
	if len(snapshotPrefix(tree, now, 5)) != 0 {
		t.Fatal("不应产生空标题")
	}
}
