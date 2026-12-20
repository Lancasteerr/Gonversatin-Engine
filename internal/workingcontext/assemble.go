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
func (w *WorkingContext) Prepare(ctx context.Context, tools []conversation.ToolDefinition) (request conversation.ModelRequest, err error) {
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
		Messages: slices.Concat(system, w.current), Tools: tools,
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
	memory, err := w.memoryPrefix(ctx, now, remaining)
	if err != nil {
		return conversation.ModelRequest{}, err
	}
	var prefix []conversation.Message
	for _, m := range memory {
		if takeMessages([]conversation.Message{m}, &remaining) {
			prefix = append(prefix, m)
		}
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

func fitLines(title string, lines []string, budget int) []string {
	used := conversation.Message{Text: title}.EstimatedTokens()
	for i, line := range lines {
		used += len(line) + 1
		if used > budget {
			return lines[:i]
		}
	}
	return lines
}

func appendContext(prefix []conversation.Message, title string, lines []string, budget int) []conversation.Message {
	return appendLines(prefix, title, fitLines(title, lines, budget))
}

func appendLines(prefix []conversation.Message, title string, lines []string) []conversation.Message {
	if len(lines) == 0 {
		return prefix
	}
	return append(prefix, conversation.Message{Kind: conversation.User, Text: title + "\n" + strings.Join(lines, "\n")})
}
