package web

import "gonversatin/internal/conversation"

type toolStatus struct {
	Name   string                     `json:"name"`
	Status conversation.ReceiptStatus `json:"status"`
}

// 调用 ID 仅在同一批次内唯一。按调用顺序输出，缺回执时保留未确认状态。
func toolStatuses(events []conversation.Message) []toolStatus {
	type key struct {
		seq int64
		id  string
	}
	positions := make(map[key]int)
	var out []toolStatus
	for _, event := range events {
		switch event.Kind {
		case conversation.AssistantToolCalls:
			for _, call := range event.ToolCalls {
				positions[key{event.Seq, call.ID}] = len(out)
				out = append(out, toolStatus{call.Name, conversation.Unconfirmed})
			}
		case conversation.ToolReceipt:
			r := event.Receipt
			if r == nil {
				continue
			}
			i, ok := positions[key{r.AssistantSeq, r.CallID}]
			if ok && (r.Status == conversation.Succeeded || r.Status == conversation.Failed) {
				out[i].Status = r.Status
			}
		}
	}
	return out
}
