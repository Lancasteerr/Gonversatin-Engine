package workingcontext

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"gonversatin/internal/conversation"
)

// Prepare 每步重新核算当前请求，历史只在首次推理时向前扩展。
func (w *WorkingContext) Prepare(ctx context.Context, tools []conversation.ToolDefinition, output *conversation.OutputSchema) (request conversation.ModelRequest, err error) {
	if err = ctx.Err(); err != nil {
		return conversation.ModelRequest{}, err
	}
	var stats Observation
	if w.manager.Observe != nil {
		defer func() { w.observeRecent(stats, err) }()
	}
	now := time.Now()
	b := w.manager.Budget
	system := []conversation.Message{{Kind: conversation.System, Text: w.manager.SystemPrompt}}
	request = conversation.ModelRequest{
		Messages: slices.Concat(system, w.current), Tools: tools, OutputSchema: output,
		MaxOutputTokens: b.OutputTokens, RuntimeContext: w.manager.runtimeTail(now),
	}
	remaining := b.inputLimit() - request.EstimatedTokens()
	if remaining < 0 {
		return conversation.ModelRequest{}, fmt.Errorf("%w（必需输入超出 %d）", ErrBudgetExceeded, -remaining)
	}
	recovery := w.recovery
	if !takeMessages(recovery, &remaining) {
		recovery = nil
	}
	prefix, err := w.loadSnapshotPrefix(ctx, now, remaining)
	if err != nil {
		return conversation.ModelRequest{}, err
	}
	if !takeMessages(prefix, &remaining) {
		prefix = nil
	}
	total, raw := b.historyLimits(remaining)
	if w.selected == nil {
		h := new(historySelection)
		if err = h.selectRaw(ctx, w.journal, raw); err != nil {
			return conversation.ModelRequest{}, err
		}
		if err = h.selectSummaries(ctx, w.journal, total); err != nil {
			return conversation.ModelRequest{}, err
		}
		if err = h.fillGaps(ctx, w.journal, w.manager.Fallback, total, &stats); err != nil {
			return conversation.ModelRequest{}, err
		}
		w.selected = h
	} else if err = w.selected.shrink(ctx, w.journal, total); err != nil {
		return conversation.ModelRequest{}, err
	}
	if err = ctx.Err(); err != nil {
		return conversation.ModelRequest{}, err
	}
	request.Messages = slices.Concat(system, prefix, w.selected.messages(), recovery, w.current)
	if request.EstimatedTokens() > b.inputLimit() {
		return conversation.ModelRequest{}, ErrBudgetExceeded
	}
	return request, nil
}

func takeMessages(messages []conversation.Message, remaining *int) bool {
	cost := 0
	for _, message := range messages {
		cost += message.EstimatedTokens()
	}
	if cost > *remaining {
		return false
	}
	*remaining -= cost
	return true
}

// 快照与概要各自占一条用户消息，没有正文时省略整个区块。
func contextBlock(title string, lines []string) []conversation.Message {
	if len(lines) == 0 {
		return nil
	}
	return []conversation.Message{{Kind: conversation.User, Text: title + "\n" + strings.Join(lines, "\n")}}
}
