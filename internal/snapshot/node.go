// Package snapshot 维护单账号共享的主题树。聊天只读已发布版本，DreamRun 编辑独立副本。
package snapshot

import (
	"errors"
	"slices"
	"strings"
	"time"
)

// Memory 只向整理模型暴露消费序号、正文与用户输入时间，原文定位信息留在存储层。
type Memory struct {
	ID         int64     `json:"id"`
	Content    string    `json:"content"`
	ObservedAt time.Time `json:"observed_at"`
}

// Period 以用户时区的自然日表达。同日表示单日，省略 end 表示从 start 起。
type Period struct {
	Start string `json:"start"`
	End   string `json:"end,omitempty"`
}

type Node struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Content      string    `json:"content,omitempty"`
	Time         *Period   `json:"time,omitempty"`
	Status       string    `json:"status,omitempty"`
	LastActiveAt time.Time `json:"last_active_at,omitzero"`
	Children     Tree      `json:"children,omitempty"`
}

type Tree []*Node

var statuses = []string{"planned", "active", "paused", "completed", "cancelled"}

func (n *Node) validate() error {
	if strings.TrimSpace(n.Title) == "" || strings.ContainsRune(n.Title+n.Content, 0) {
		return errors.New("标题为空或正文包含空字符")
	}
	if n.Status != "" && !slices.Contains(statuses, n.Status) {
		return errors.New("事项状态无效")
	}
	if p := n.Time; p != nil {
		if _, err := time.Parse(time.DateOnly, p.Start); err != nil {
			return errors.New("开始日期须为 YYYY-MM-DD")
		}
		if p.End != "" {
			if _, err := time.Parse(time.DateOnly, p.End); err != nil || p.End < p.Start {
				return errors.New("结束日期无效或早于开始日期")
			}
		}
	}
	if n.LastActiveAt.IsZero() && (n.Content != "" || n.Time != nil || n.Status != "") {
		return errors.New("新认知需要关联记忆或来源节点")
	}
	return nil
}

// clone 保证编辑和发布前的任何失败都不会改变调用者持有的树。
func (tree Tree) clone() Tree {
	out := make(Tree, len(tree))
	for i, node := range tree {
		n := *node
		if node.Time != nil {
			p := *node.Time
			n.Time = &p
		}
		n.Children = node.Children.clone()
		out[i] = &n
	}
	return out
}

// find 同时返回所属的子列表，移动和删除都只改变一条父子关系。
func (tree *Tree) find(id string) (*Tree, int, *Node) {
	for i, n := range *tree {
		if n.ID == id {
			return tree, i, n
		}
		if list, index, child := n.Children.find(id); child != nil {
			return list, index, child
		}
	}
	return nil, 0, nil
}
