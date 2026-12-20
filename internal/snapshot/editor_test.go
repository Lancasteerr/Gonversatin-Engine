package snapshot

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func TestEditLifecycle(t *testing.T) {
	old := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	recent := old.Add(72 * time.Hour)
	tree := Tree{{ID: "p", Title: "项目", Children: Tree{
		{ID: "a", Title: "设计", Content: "初版", Status: "active", Time: &Period{Start: "2026-10-01"}, LastActiveAt: old},
		{ID: "b", Title: "部署", LastActiveAt: old},
	}}}
	e := NewEditor(tree, []Memory{{ID: 1, ObservedAt: recent}, {ID: 2, ObservedAt: old}})
	apply := func(name, raw string) string {
		t.Helper()
		id, err := e.Apply(name, []byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	// 重复和延迟到达的证据只改变活动时间。兄弟节点、正式快照都不受影响。
	apply("update_node", `{"id":"a","memory_ids":[1]}`)
	apply("update_node", `{"id":"a","memory_ids":[2]}`)
	a := e.Nodes[0].Children[0]
	if a.LastActiveAt != recent || a.Content != "初版" || e.Nodes[0].Children[1].LastActiveAt != old || tree[0].Children[0].LastActiveAt != old {
		t.Fatal("确认污染其他节点")
	}
	apply("update_node", `{"id":"a","parent_id":null,"time":null,"status":null}`)
	if a.Time != nil || a.Status != "" || len(e.Nodes) != 2 || a.LastActiveAt != recent {
		t.Fatal("清空或移动错误")
	}
	child := apply("create_node", `{"parent_id":"a","title":"结论","content":"采用快照","source_node_ids":["a"]}`)
	if a.Children[0].LastActiveAt != recent {
		t.Fatal("拆分未继承时间")
	}
	apply("update_node", fmt.Sprintf(`{"id":"b","source_node_ids":[%q],"content":"合并结论"}`, child))
	apply("remove_node", fmt.Sprintf(`{"id":%q}`, child))
	if len(a.Children) != 0 || e.Nodes[0].Children[0].LastActiveAt != recent {
		t.Fatal("合并失败")
	}
}

func TestRejectInvalidEdit(t *testing.T) {
	e := NewEditor(Tree{{ID: "p", Title: "父", Children: Tree{{ID: "c", Title: "子"}}}}, nil)
	before, _ := json.Marshal(e.Nodes)
	for _, tc := range [][2]string{
		{"create_node", `{"title":"无依据","content":"猜测"}`},
		{"remove_node", `{"id":"p"}`},
		{"update_node", `{"id":"p","parent_id":"c"}`},
		{"update_node", `{"id":"c","parent_id":"c"}`},
		{"update_node", `{"id":"p","memory_ids":[99]}`},
		{"update_node", `{"id":"p","source_node_ids":["未知"]}`},
		{"update_node", `{"id":"p","time":{"start":"2026-02-30"}}`},
		{"update_node", `{"id":"p","title":null}`},
		{"update_node", `{"id":"c","children":[]}`},
		{"update_node", `{"id":"c","last_active_at":"2026-01-01"}`},
	} {
		if _, err := e.Apply(tc[0], []byte(tc[1])); err == nil {
			t.Fatal(tc)
		}
		after, _ := json.Marshal(e.Nodes)
		if string(before) != string(after) {
			t.Fatalf("校验失败时工作副本被修改 %s", after)
		}
	}
}
