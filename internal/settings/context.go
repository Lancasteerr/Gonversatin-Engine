package settings

import (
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
	budget.SummaryOutputTokens, err = Int(lookup, "CONTEXT_SUMMARY_OUTPUT_TOKENS", budget.SummaryOutputTokens)
	if err != nil {
		return budget, err
	}
	return budget, budget.Validate()
}

func RuntimeLocation(lookup Lookup) (*time.Location, error) {
	enabled, err := Bool(lookup, "CONTEXT_RUNTIME_CONTEXT_ENABLED", false)
	if err != nil || !enabled {
		return nil, err
	}
	return Location(lookup)
}

// Location 也用于整理日期和快照日期，即使聊天时间尾注关闭。
func Location(lookup Lookup) (*time.Location, error) {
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
