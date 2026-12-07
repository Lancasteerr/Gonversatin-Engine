package workingcontext

import (
	"fmt"
	"slices"
	"strings"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
)

func (w *WorkingContext) assembleRecent(tools []conversation.ToolDefinition, tail string, memory []conversation.Message, entries []shortterm.Entry, allowExtra bool) (conversation.ModelRequest, []conversation.Turn, error) {
	system := []conversation.Message{{Kind: conversation.System, Text: w.manager.SystemPrompt}}
	request := conversation.ModelRequest{
		Messages: slices.Concat(system, w.current), Tools: tools,
		MaxOutputTokens: w.manager.Budget.OutputTokens, RuntimeContext: tail,
	}
	remaining := w.manager.Budget.inputLimit() - request.EstimatedTokens()
	if remaining < 0 {
		return conversation.ModelRequest{}, nil, fmt.Errorf("%w（必需输入超出 %d）", ErrBudgetExceeded, -remaining)
	}

	// 中断操作的恢复证据与两个完整历史 Run 分开计算。
	recovery := w.recent.recovery
	if !takeMessages(recovery, &remaining) {
		recovery = nil
	}
	turns, raw := w.recent.turns, w.recent.raw
	recentStart := max(0, len(turns)-w.manager.Budget.KeepRecentRuns)
	admitted := make(map[string]bool)
	for i := len(turns) - 1; i >= recentStart; i-- {
		id := turns[i].RunID
		if len(raw[id]) == 0 || !takeMessages(raw[id], &remaining) {
			break
		}
		admitted[id] = true
	}
	covered := make(map[string]string, len(entries))
	for _, entry := range entries {
		covered[entry.RunID] = entry.Text
	}
	var gaps []conversation.Turn
	for _, turn := range turns {
		if !admitted[turn.RunID] && covered[turn.RunID] == "" {
			gaps = append(gaps, turn)
		}
	}

	var prefix []conversation.Message
	for _, message := range memory {
		if takeMessages([]conversation.Message{message}, &remaining) {
			prefix = append(prefix, message)
		}
	}
	if allowExtra {
		for i := recentStart - 1; i >= max(0, recentStart-rawFallbackRuns); i-- {
			id := turns[i].RunID
			if covered[id] == "" && len(raw[id]) != 0 && takeMessages(raw[id], &remaining) {
				admitted[id] = true
			}
		}
	}

	lines := make([]string, 0, len(entries))
	for i := len(turns) - 1; i >= 0; i-- {
		turn := turns[i]
		if summary := covered[turn.RunID]; !admitted[turn.RunID] && summary != "" {
			date := turn.CompletedAt.UTC().Format("2006-01-02")
			lines = append(lines, "• "+date+" "+summary)
		}
	}
	shortLimit := min(remaining, w.manager.Recent.ShortTermTokens)
	prefix = appendRecentSummaries(prefix, lines, shortLimit)
	var history []conversation.Message
	for _, turn := range turns {
		if admitted[turn.RunID] {
			history = append(history, raw[turn.RunID]...)
		}
	}
	request.Messages = slices.Concat(system, prefix, history, recovery, w.current)
	if request.EstimatedTokens() > w.manager.Budget.inputLimit() {
		return conversation.ModelRequest{}, nil, ErrBudgetExceeded
	}
	return request, gaps, nil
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

func appendRecentSummaries(prefix []conversation.Message, newestFirst []string, budget int) []conversation.Message {
	const title = "近期对话概要（供参考）"
	lines := fitLines(title, newestFirst, budget)
	slices.Reverse(lines)
	return appendLines(prefix, title, lines)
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
