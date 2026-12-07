package workingcontext

import (
	"context"
	"fmt"
	"slices"
	"time"

	"gonversatin/internal/conversation"
)

// prepareLegacy 保留旧摘要的回退入口，近期窗口使用独立的组装流程。
func (w *WorkingContext) prepareLegacy(ctx context.Context, tools []conversation.ToolDefinition) (conversation.ModelRequest, error) {
	request := w.request(w.summary.Text, w.history, tools)
	tokens := estimateRequest(request)
	budget := w.manager.Budget
	var summaryErr error
	// 长历史可能需要分批，但单次推理准备只允许有限的额外模型调用。
	for attempts := 0; attempts < 2 && tokens >= budget.CompactThreshold && w.manager.Summarize != nil; attempts++ {
		plan, err := w.planCompaction(tokens)
		if err != nil {
			return conversation.ModelRequest{}, err
		}
		if plan.end == 0 {
			break
		}
		text, err := w.summarize(ctx, plan.request)
		if err != nil {
			summaryErr = err
			break
		}
		history := w.history[plan.end:]
		next := w.request(text, history, tools)
		count := estimateRequest(next)
		if count >= tokens {
			break
		}
		state := SummaryState{
			Text: text, CompactedUntilSeq: plan.until, Tokens: len(text), Version: w.summary.Version + 1,
		}
		if err := w.journal.SaveSummary(ctx, state); err != nil {
			return conversation.ModelRequest{}, fmt.Errorf("提交摘要与游标: %w", err)
		}
		w.summary, w.history = state, slices.Clone(history)
		request, tokens = next, count
		if tokens <= budget.inputLimit() {
			break
		}
	}
	if err := ctx.Err(); err != nil {
		return conversation.ModelRequest{}, err
	}
	if tokens > budget.inputLimit() {
		if summaryErr != nil {
			return conversation.ModelRequest{}, fmt.Errorf("%w（估算 %d，上限 %d，摘要失败: %v）", ErrBudgetExceeded, tokens, budget.inputLimit(), summaryErr)
		}
		return conversation.ModelRequest{}, fmt.Errorf("%w（估算 %d，上限 %d）", ErrBudgetExceeded, tokens, budget.inputLimit())
	}
	return request, nil
}

func (w *WorkingContext) request(summary string, history []conversation.Message, tools []conversation.ToolDefinition) conversation.ModelRequest {
	prefix := []conversation.Message{{Kind: conversation.System, Text: w.manager.SystemPrompt}}
	if summary != "" {
		// 历史摘要是对话资料，作为用户侧上下文放在原文之前。
		prefix = append(prefix, conversation.Message{Kind: conversation.User, Text: "历史会话摘要（供参考）\n" + summary})
	}
	return conversation.ModelRequest{
		Messages: slices.Concat(prefix, history, w.current), Tools: tools, MaxOutputTokens: w.manager.Budget.OutputTokens,
		RuntimeContext: w.manager.runtimeTail(time.Now()),
	}
}
