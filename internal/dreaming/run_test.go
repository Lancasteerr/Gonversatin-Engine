package dreaming

import (
	"context"
	"strings"
	"testing"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/snapshot"
)

type dreamStore struct {
	tree   snapshot.Tree
	batch  []snapshot.Memory
	cursor int64
}

func (s *dreamStore) DreamBatch(context.Context, int) (int64, snapshot.Tree, []snapshot.Memory, error) {
	return s.cursor, s.tree, s.batch, nil
}
func (s *dreamStore) PublishSnapshot(_ context.Context, prev, next int64, tree snapshot.Tree) (bool, error) {
	if prev != s.cursor {
		return false, nil
	}
	s.cursor = next
	if tree != nil {
		s.tree = tree
	}
	return true, nil
}

func edits(args string) conversation.Message {
	return conversation.Message{Kind: conversation.AssistantToolCalls, ToolCalls: []conversation.ToolCall{{ID: "c", Name: "create_node", Arguments: args}}}
}

func TestDreamRunPrefix(t *testing.T) {
	ctx := t.Context()
	s := &dreamStore{}
	job := DreamRun{Store: s, MaxSteps: 3, BatchSize: 8, InputTokens: 16000, OutputTokens: 1000}
	if ok, err := job.Run(ctx); err != nil || ok {
		t.Fatal("空批不应发起推理")
	}
	at := time.Now().Add(-48 * time.Hour).UTC().Truncate(time.Second)
	s.batch = []snapshot.Memory{{ID: 3, Content: "使用 Go", ObservedAt: at}, {ID: 5, Content: strings.Repeat("超长", 5000), ObservedAt: at}}
	steps := 0
	job.Complete = func(_ context.Context, r conversation.ModelRequest) (conversation.Message, error) {
		steps++
		if r.OutputSchema != dreamSchema || len(r.Tools) != 3 || r.EstimatedTokens() > job.InputTokens || strings.Contains(r.Messages[2].Text, "超长") {
			t.Fatal("预算或工具错误")
		}
		if steps == 1 {
			return edits(`{"title":"项目","content":"Go","memory_ids":[3]}`), nil
		}
		if len(r.Messages) != 5 || r.Messages[4].Receipt.CallID != "c" || !strings.Contains(r.Messages[1].Text, `"silent_hours":48`) {
			t.Fatal("工作副本或回执没有更新")
		}
		return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Completed":true}`}, nil
	}
	if ok, err := job.Run(ctx); err != nil || !ok || steps != 2 || s.cursor != 3 || len(s.tree) != 1 || !s.tree[0].LastActiveAt.Equal(at) {
		t.Fatalf("发布失败: %v %+v", err, s)
	}
	// 发布前缀后的超长首条不允许跳过。
	s.batch = s.batch[1:]
	if _, err := job.Run(ctx); err == nil || s.cursor != 3 {
		t.Fatal("跳过超长记忆")
	}
}

func TestDreamFailuresKeepSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name   string
		answer conversation.Message
	}{
		{"非法来源", edits(`{"title":"主题","memory_ids":[2]}`)},
		{"未完成", conversation.Message{Kind: conversation.AssistantFinal, Text: "整份快照"}},
		{"旧协议", conversation.Message{Kind: conversation.AssistantFinal, Text: "完成"}},
		{"否定", conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Completed":false}`}},
		{"缺失", conversation.Message{Kind: conversation.AssistantFinal, Text: `{}`}},
		{"重复", conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Completed":true,"Completed":true}`}},
		{"意外采集", conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Completed":true,"Memories":[]}`}},
		{"字符串", conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Completed":"true"}`}},
		{"步数耗尽", edits(`{"title":"另一个主题"}`)},
		{"输入超限", edits(`{"title":"` + strings.Repeat("a", 16000) + `"}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &dreamStore{tree: snapshot.Tree{{ID: "a", Title: "原题"}}, batch: []snapshot.Memory{{ID: 1, Content: "测试", ObservedAt: time.Now()}}}
			job := DreamRun{Store: s, MaxSteps: 3, BatchSize: 1, InputTokens: 16000, OutputTokens: 1000}
			job.Complete = func(_ context.Context, r conversation.ModelRequest) (conversation.Message, error) {
				if len(r.Messages) == 3 {
					return edits(`{"title":"草稿","memory_ids":[1]}`), nil
				}
				return tc.answer, nil
			}
			if ok, err := job.Run(t.Context()); ok || err == nil || s.cursor != 0 || len(s.tree) != 1 {
				t.Fatalf("失败时污染快照 %v", err)
			}
		})
	}
}

// 父主题展示子树活动，自身和兄弟的静默时长相互独立。
func TestIndependentSilence(t *testing.T) {
	now := time.Now()
	tree := snapshot.Tree{{Title: "项目", LastActiveAt: now.Add(-300 * time.Hour), Children: snapshot.Tree{
		{Title: "旧", LastActiveAt: now.Add(-200 * time.Hour)},
		{Title: "新", LastActiveAt: now},
	}}}
	v, _ := view(tree, now)
	if *v[0].Subtree != 0 || *v[0].Silent != 300 || *v[0].Children[0].Silent != 200 {
		t.Fatal(v)
	}
}
