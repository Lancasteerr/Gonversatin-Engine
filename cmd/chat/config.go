package main

import (
	"fmt"
	"os"
	"strconv"

	"gonversatin/internal/workingcontext"
)

// loadBudget 将与模型配置相关的预算集中读取，在创建会话前验证配置。
func loadBudget() (workingcontext.Budget, error) {
	budget := workingcontext.DefaultBudget()
	fields := []struct {
		name  string
		value *int
	}{
		{"QWEN_CONTEXT_WINDOW", &budget.ContextWindowTokens},
		{"QWEN_MAX_OUTPUT_TOKENS", &budget.OutputTokens},
		{"CONTEXT_COMPACT_THRESHOLD", &budget.CompactThreshold},
		{"CONTEXT_COMPACT_TARGET", &budget.CompactTarget},
		{"CONTEXT_KEEP_RECENT_RUNS", &budget.KeepRecentRuns},
		{"CONTEXT_SUMMARY_OUTPUT_TOKENS", &budget.SummaryOutputTokens},
	}
	for _, field := range fields {
		if value, ok := os.LookupEnv(field.name); ok {
			number, err := strconv.Atoi(value)
			if err != nil {
				return budget, fmt.Errorf("%s 必须是整数", field.name)
			}
			*field.value = number
		}
	}
	return budget, budget.Validate()
}
