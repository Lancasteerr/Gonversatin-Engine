package workingcontext

import (
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/snapshot"
)

// snapshotPrefix 只向聊天提供可读正文。按完整节点计费，跳过父节点时也跳过其子树。
func snapshotPrefix(tree snapshot.Tree, now time.Time, budget int) []conversation.Message {
	if len(tree) == 0 {
		return nil
	}
	today := now.Format(time.DateOnly)
	title := "用户快照（供参考，今天 " + today + "）"
	remaining := budget - conversation.Message{Text: title}.EstimatedTokens()
	var lines []string
	var visit func(snapshot.Tree, string)
	visit = func(nodes snapshot.Tree, indent string) {
		for _, node := range nodes {
			line := indent + "• " + node.Title
			if date := node.Time; date != nil {
				line += " [" + date.Start
				switch {
				case date.End == "":
					line += " 起"
				case date.End != date.Start:
					line += " 至 " + date.End
				}
				if date.End != "" && date.End < today {
					line += "，日期已过"
				}
				line += "]"
			}
			if node.Status != "" {
				line += " [" + node.Status + "]"
			}
			if node.Content != "" {
				line += " " + node.Content
			}
			if len(line)+1 > remaining {
				continue
			}
			remaining -= len(line) + 1
			lines = append(lines, line)
			visit(node.Children, indent+"  ")
		}
	}
	visit(tree, "")
	return appendLines(nil, title, lines)
}
