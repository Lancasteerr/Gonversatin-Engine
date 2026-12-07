package settings

import (
	"errors"
	"fmt"
	"time"
	_ "time/tzdata" // Windows 环境也能加载 IANA 时区。

	"gonversatin/internal/workingcontext"
)

// Budget 为临时摘要和后台作业提供一致的模型窗口配置。
func Budget(lookup Lookup) (workingcontext.Budget, error) {
	budget := workingcontext.DefaultBudget()
	var err error
	if budget.ContextWindowTokens, err = Int(lookup, "QWEN_CONTEXT_WINDOW", budget.ContextWindowTokens); err != nil {
		return budget, err
	}
	if budget.OutputTokens, err = Int(lookup, "QWEN_MAX_OUTPUT_TOKENS", budget.OutputTokens); err != nil {
		return budget, err
	}
	// 较小的模型窗口也可以用默认回退参数，显式旧阈值仍按原规则校验。
	budget.CompactThreshold = min(budget.CompactThreshold, budget.ContextWindowTokens-budget.OutputTokens-1)
	budget.CompactTarget = min(budget.CompactTarget, budget.CompactThreshold-1)
	fields := []struct {
		name  string
		value *int
	}{
		{"CONTEXT_COMPACT_THRESHOLD", &budget.CompactThreshold},
		{"CONTEXT_COMPACT_TARGET", &budget.CompactTarget},
		{"CONTEXT_KEEP_RECENT_RUNS", &budget.KeepRecentRuns},
		{"CONTEXT_SUMMARY_OUTPUT_TOKENS", &budget.SummaryOutputTokens},
	}
	for _, field := range fields {
		value, err := Int(lookup, field.name, *field.value)
		if err != nil {
			return budget, err
		}
		*field.value = value
	}
	return budget, budget.Validate()
}

func WindowRuns(lookup Lookup) (int, error) {
	messages, err := Int(lookup, "CONTEXT_SHORT_TERM_MESSAGES", 48)
	if err != nil {
		return 0, err
	}
	if messages < 2 {
		return 0, errors.New("CONTEXT_SHORT_TERM_MESSAGES 至少需要容纳一轮对话")
	}
	// 用户消息与最终回复成对保留，奇数预算向下取完整轮次。
	return messages / 2, nil
}

func RuntimeLocation(lookup Lookup) (*time.Location, error) {
	enabled, err := Bool(lookup, "CONTEXT_RUNTIME_CONTEXT_ENABLED", false)
	if err != nil || !enabled {
		return nil, err
	}
	name, ok := lookup("CONTEXT_TIMEZONE")
	if !ok {
		name = "UTC"
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("CONTEXT_TIMEZONE 不是有效的 IANA 时区: %w", err)
	}
	return location, nil
}
