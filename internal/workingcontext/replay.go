package workingcontext

import (
	"fmt"

	"gonversatin/internal/conversation"
)

type receiptKey struct {
	assistantSeq int64
	callID       string
}

// replayHistory 将每批回执放在原 assistant 后。恢复说明只属于模型视图。
func replayHistory(history []conversation.Message) ([]conversation.Message, error) {
	receipts := make(map[receiptKey]conversation.Message)
	for _, message := range history {
		if message.Kind != conversation.ToolReceipt {
			continue
		}
		if message.Receipt == nil {
			return nil, fmt.Errorf("工具回执 %d 内容缺失", message.Seq)
		}
		key := receiptKey{assistantSeq: message.Receipt.AssistantSeq, callID: message.Receipt.CallID}
		if _, exists := receipts[key]; exists {
			return nil, fmt.Errorf("工具回执 %d 重复", message.Seq)
		}
		receipts[key] = message
	}
	result := make([]conversation.Message, 0, len(history))
	for _, message := range history {
		if message.Kind == conversation.ToolReceipt {
			continue
		}
		result = append(result, message)
		for _, call := range message.ToolCalls {
			key := receiptKey{assistantSeq: message.Seq, callID: call.ID}
			receipt, ok := receipts[key]
			if ok {
				if receipt.RunID != message.RunID || receipt.Seq <= message.Seq {
					return nil, fmt.Errorf("工具回执 %d 与原调用不匹配", receipt.Seq)
				}
				delete(receipts, key)
			} else {
				receipt = recoveryReceipt(message, call.ID)
			}
			result = append(result, receipt)
		}
	}
	if len(receipts) != 0 {
		return nil, fmt.Errorf("历史存在 %d 条无法配对的工具回执", len(receipts))
	}
	return result, nil
}

func recoveryReceipt(assistant conversation.Message, callID string) conversation.Message {
	return conversation.Message{
		Kind: conversation.ToolReceipt, RunID: assistant.RunID,
		Receipt: &conversation.Receipt{
			AssistantSeq: assistant.Seq, CallID: callID,
			Source: conversation.FromRecovery, Status: conversation.Unconfirmed,
			Content: "上轮中断，未收到工具回执",
		},
	}
}
