package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"

	"gonversatin/internal/workingcontext"
)

type config struct {
	databaseURL string
	qwenBaseURL string
	qwenAPIKey  string
	qwenModel   string
	budget      workingcontext.Budget
}

// loadConfig 先查进程环境，再查 .env；解析文件时不改写进程环境。
func loadConfig(path string, lookupEnv func(string) (string, bool)) (config, error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return config{}, fmt.Errorf("读取配置文件: %w", err)
	}
	// 兼容带 UTF-8 BOM 的 Windows 配置文件。
	values, err := godotenv.UnmarshalBytes(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	if err != nil {
		// 解析错误可能包含文件原文，避免在终端显示密钥或连接串。
		return config{}, fmt.Errorf("配置文件 %s 格式无效，请检查变量赋值和引号", path)
	}
	lookup := func(name string) (string, bool) {
		if value, ok := lookupEnv(name); ok {
			return value, true
		}
		value, ok := values[name]
		return value, ok
	}

	var cfg config
	for _, field := range []struct {
		name  string
		value *string
	}{
		{"DATABASE_URL", &cfg.databaseURL},
		{"QWEN_BASE_URL", &cfg.qwenBaseURL},
		{"DASHSCOPE_API_KEY", &cfg.qwenAPIKey},
	} {
		value, _ := lookup(field.name)
		if strings.TrimSpace(value) == "" {
			return config{}, fmt.Errorf("需要配置 %s", field.name)
		}
		*field.value = value
	}
	cfg.qwenModel, _ = lookup("QWEN_MODEL")
	if cfg.qwenModel == "" {
		cfg.qwenModel = "qwen4-max"
	}
	cfg.budget, err = loadBudget(lookup)
	return cfg, err
}

// loadBudget 用合并后的配置覆盖预算默认值，然后统一校验。
func loadBudget(lookup func(string) (string, bool)) (workingcontext.Budget, error) {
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
		if value, ok := lookup(field.name); ok {
			number, err := strconv.Atoi(value)
			if err != nil {
				return budget, fmt.Errorf("%s 必须是整数", field.name)
			}
			*field.value = number
		}
	}
	return budget, budget.Validate()
}
