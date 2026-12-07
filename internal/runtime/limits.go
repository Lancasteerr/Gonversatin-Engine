package runtime

import (
	"errors"
	"fmt"

	"gonversatin/internal/conversation"
	"gonversatin/internal/workingcontext"
)

var (
	ErrInputTooLarge = errors.New("用户输入过大")
	ErrRunTooLarge   = errors.New("本轮累计上下文超过上限")
)

const oversizedResult = "结果过大，未提供结果正文。执行状态见回执。"

// Limits 为单次输入和整轮事件设上限。零值保留已有 Runtime 调用方的行为。
type Limits struct {
	InputBytes      int
	ToolResultBytes int
	ToolArgsBytes   int
	ToolBatchCalls  int
	RunTokens       int
}

func DefaultLimits() Limits {
	return Limits{InputBytes: 4096, ToolResultBytes: 1024, ToolArgsBytes: 1024, ToolBatchCalls: 4, RunTokens: 8000}
}

// CheckPrompt 可在创建会话之前调用；Run 也会在写入消息之前校验。
func (r Runtime) CheckPrompt(prompt string) error {
	if overLimit(len(prompt), r.Limits.InputBytes) {
		return ErrInputTooLarge
	}
	if !r.Limits.fitsRun(workingcontext.EstimateMessage(conversation.Message{Text: prompt})) {
		return ErrRunTooLarge
	}
	return nil
}

func overLimit(size, limit int) bool { return limit > 0 && size > limit }

func (l Limits) fitsRun(size int) bool { return !overLimit(size, l.RunTokens) }

func (l Limits) checkBatch(batch conversation.Message, current int) error {
	if overLimit(len(batch.ToolCalls), l.ToolBatchCalls) {
		return errors.New("模型返回的工具调用数量超过批次上限")
	}
	for _, call := range batch.ToolCalls {
		if overLimit(len(call.Arguments), l.ToolArgsBytes) {
			return fmt.Errorf("工具调用 %q 的参数过大", call.ID)
		}
	}
	// 派发前先给每个工具预留有界回执，避免副作用发生后无空间记载状态。
	if !l.fitsRun(current + workingcontext.EstimateMessage(batch) + minimumReceiptCost(batch.ToolCalls)) {
		return ErrRunTooLarge
	}
	return nil
}

func minimumReceiptCost(calls []conversation.ToolCall) int {
	var cost int
	for _, call := range calls {
		message := toolReceipt(0, call.ID, conversation.ToolResult{
			Status: conversation.Unconfirmed, Content: oversizedResult,
		})
		cost += workingcontext.EstimateMessage(message)
	}
	return cost
}

func toolReceipt(seq int64, callID string, result conversation.ToolResult) conversation.Message {
	source := conversation.FromTool
	if result.Status == conversation.Unconfirmed {
		source = conversation.FromRuntime
	}
	return conversation.Message{Kind: conversation.ToolReceipt, Receipt: &conversation.Receipt{
		AssistantSeq: seq, CallID: callID, Source: source, Status: result.Status, Content: result.Content,
	}}
}
