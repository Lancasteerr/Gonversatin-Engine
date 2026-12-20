package snapshot

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"slices"
	"time"
)

// Editor 只接受本批次的记忆和工作副本中仍存在的节点作为来源。
type Editor struct {
	Nodes    Tree
	observed map[int64]time.Time
}

func NewEditor(tree Tree, memories []Memory) *Editor {
	e := &Editor{Nodes: tree.clone(), observed: make(map[int64]time.Time, len(memories))}
	for _, m := range memories {
		e.observed[m.ID] = m.ObservedAt
	}
	return e
}

func (e *Editor) activity(a arguments, previous time.Time) (time.Time, error) {
	for _, id := range a.MemoryIDs {
		at, ok := e.observed[id]
		if !ok {
			return time.Time{}, errors.New("记忆不在本批输入中")
		}
		if at.After(previous) {
			previous = at
		}
	}
	for _, id := range a.SourceNodeIDs {
		_, _, n := e.Nodes.find(id)
		if n == nil {
			return time.Time{}, errors.New("来源节点不存在")
		}
		if n.LastActiveAt.After(previous) {
			previous = n.LastActiveAt
		}
	}
	return previous, nil
}

// Apply 先在局部值上完成校验，全部通过后才修改树。工具返回引擎分配或实际操作的 ID。
func (e *Editor) Apply(name string, raw json.RawMessage) (string, error) {
	a, err := decode(name, raw)
	if err != nil {
		return "", err
	}
	var list *Tree
	var index int
	var current *Node
	var next Node
	if name == "create_node" {
		next.ID = rand.Text()
	} else {
		list, index, current = e.Nodes.find(a.ID)
		if current == nil {
			return "", errors.New("目标节点不存在")
		}
		if name == "remove_node" {
			if len(current.Children) > 0 {
				return "", errors.New("请先移动或删除子节点")
			}
			*list = slices.Delete(*list, index, index+1)
			return a.ID, nil
		}
		next = *current
	}
	if err := a.patch(&next); err != nil {
		return "", err
	}
	next.LastActiveAt, err = e.activity(a, next.LastActiveAt)
	if err != nil {
		return "", err
	}
	if err := next.validate(); err != nil {
		return "", err
	}

	// 省略 parent_id 保持原位置，显式 null 将节点移动到根层。
	dest := list
	if dest == nil || len(a.ParentID) > 0 {
		dest = &e.Nodes
		if len(a.ParentID) > 0 && string(a.ParentID) != "null" {
			var id string
			if json.Unmarshal(a.ParentID, &id) != nil {
				return "", errors.New("父节点 ID 无效")
			}
			_, _, parent := e.Nodes.find(id)
			if parent == nil {
				return "", errors.New("父节点不存在")
			}
			if _, _, child := next.Children.find(id); child != nil || id == next.ID {
				return "", errors.New("不能形成循环层级")
			}
			dest = &parent.Children
		}
	}
	if current == nil {
		*dest = append(*dest, &next)
	} else {
		*current = next
		if dest != list {
			*list = slices.Delete(*list, index, index+1)
			*dest = append(*dest, current)
		}
	}
	return next.ID, nil
}
