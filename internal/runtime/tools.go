package runtime

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/workingcontext"
)

func (r Runtime) runTools(ctx context.Context, w *workingcontext.WorkingContext, batch conversation.Message, canContinue bool) error {
	if err := r.Limits.checkBatch(batch, w.CurrentTokens()); err != nil {
		return err
	}
	batch.ToolCalls = slices.Clone(batch.ToolCalls)
	seen := make(map[string]bool, len(batch.ToolCalls))
	if len(batch.ToolCalls) == 0 {
		return errors.New("模型返回空工具批次")
	}
	for i, call := range batch.ToolCalls {
		if call.ID == "" || seen[call.ID] {
			return fmt.Errorf("工具调用 ID 缺失或重复: %q", call.ID)
		}
		seen[call.ID] = true
		batch.ToolCalls[i].Pending = true
	}

	// 整批调用先提交。提交结果不明确时也停止派发，下一轮以数据库为准。
	seq, err := w.Append(ctx, batch)
	if err != nil {
		return err
	}
	if !canContinue {
		return ErrStepLimit
	}
	remaining := minimumReceiptCost(batch.ToolCalls)
	for i, call := range batch.ToolCalls {
		if err := ctx.Err(); err != nil {
			return err
		}
		remaining -= minimumReceiptCost(batch.ToolCalls[i : i+1])
		result := r.executeTool(ctx, call)
		message := toolReceipt(seq, call.ID, result)
		if overLimit(len(result.Content), r.Limits.ToolResultBytes) ||
			!r.Limits.fitsRun(w.CurrentTokens()+workingcontext.EstimateMessage(message)+remaining) {
			message.Receipt.Content = oversizedResult
			message.Receipt.ResultTooLarge = true
		}
		if err := appendReceipt(ctx, w, message); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (r Runtime) executeTool(ctx context.Context, call conversation.ToolCall) conversation.ToolResult {
	toolCtx, cancel := context.WithTimeout(ctx, r.ToolTimeout)
	defer cancel()
	// 缓冲一个结果，让超时后返回的执行器可以退出，不再影响本轮回执。
	results := make(chan conversation.ToolResult, 1)
	go func() { results <- r.Tools.Execute(toolCtx, call) }()
	select {
	case result := <-results:
		return result
	case <-toolCtx.Done():
		// 若结果与取消同时到达，优先保存已经收到的真实结果。
		select {
		case result := <-results:
			return result
		default:
		}
		content := "等待超时，执行结果未确认"
		if errors.Is(toolCtx.Err(), context.Canceled) {
			content = "等待中断，执行结果未确认"
		}
		return conversation.ToolResult{Status: conversation.Unconfirmed, Content: content}
	}
}

func appendReceipt(ctx context.Context, w *workingcontext.WorkingContext, message conversation.Message) error {
	if ctx.Err() != nil {
		// CLI 已取消时，给已观察到的结果一次短暂的提交机会。
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		ctx = cleanup
	}
	_, err := w.Append(ctx, message)
	return err
}
