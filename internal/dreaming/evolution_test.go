package dreaming

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/snapshot"
)

// 在完全相同的观测时间下改变无关编辑次数。整理旧主题的文案不会给它续期。
func TestSilenceIndependentOfUnrelatedTraffic(t *testing.T) {
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	old := now.Add(-90 * 24 * time.Hour)
	tree := snapshot.Tree{
		{ID: "project", Title: "项目", Content: "已有成果", LastActiveAt: old},
		{ID: "other", Title: "其他主题", LastActiveAt: old},
	}
	for _, count := range []int{1, 100} {
		current := tree
		for i := 1; i <= count; i++ {
			at := old.Add(now.Sub(old) * time.Duration(i) / time.Duration(count))
			editor := snapshot.NewEditor(current, []snapshot.Memory{{ID: 1, ObservedAt: at}})
			if _, err := editor.Apply("update_node", []byte(`{"id":"other","memory_ids":[1]}`)); err != nil {
				t.Fatal(err)
			}
			if _, err := editor.Apply("update_node", []byte(`{"id":"project","title":"项目背景"}`)); err != nil {
				t.Fatal(err)
			}
			current = editor.Nodes
		}
		rendered, _ := view(current, now)
		if *rendered[0].Silent != 90*24 || rendered[0].Content != "已有成果" || *rendered[1].Silent != 0 {
			t.Fatal(count, rendered)
		}
		// 新证据到来后沿用原节点，恢复活跃并保留已有成果。
		editor := snapshot.NewEditor(current, []snapshot.Memory{{ID: 2, ObservedAt: now}})
		if _, err := editor.Apply("update_node", []byte(`{"id":"project","status":"active","memory_ids":[2]}`)); err != nil {
			t.Fatal(err)
		}
		rendered, _ = view(editor.Nodes, now)
		if *rendered[0].Silent != 0 || rendered[0].Status != "active" || rendered[0].Content != "已有成果" {
			t.Fatal(rendered)
		}
	}
}

// 输出虽然还能放进模型窗口，但超出存储容量时不能发布或消费该批次。
func TestRejectOverCapacityOnPublish(t *testing.T) {
	store := &dreamStore{batch: []snapshot.Memory{{ID: 1, Content: "新信息", ObservedAt: time.Now()}}}
	job := DreamRun{Store: store, BatchSize: 1, MaxSteps: 5, InputTokens: 30000, OutputTokens: 5000}
	calls := 0
	job.Complete = func(_ context.Context, req conversation.ModelRequest) (conversation.Message, error) {
		calls++
		if calls <= 3 {
			args, err := json.Marshal(map[string]any{"title": "项目", "content": strings.Repeat("a", 3400), "memory_ids": []int{1}})
			return edits(string(args)), err
		}
		return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Completed":true}`}, nil
	}
	if ok, err := job.Run(t.Context()); ok || err == nil || calls != 4 || store.cursor != 0 || len(store.tree) != 0 {
		t.Fatal("超出快照容量未回滚", err, calls)
	}
}
