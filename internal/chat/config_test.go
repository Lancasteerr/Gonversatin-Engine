package chat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gonversatin/internal/settings"
	"gonversatin/internal/workingcontext"
)

// 同时覆盖文件读取和聊天配置解析。
func loadConfig(path string, lookupEnv settings.Lookup) (config, error) {
	lookup, err := settings.Read(path, lookupEnv)
	if err != nil {
		return config{}, err
	}
	return parseConfig(lookup)
}

// 模拟进程变量与文件同时设置，覆盖优先级、引号和 Windows 换行。
func TestLoadConfigPrecedence(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	file := "\xef\xbb\xbfDATABASE_URL=postgres://file/database\r\n" +
		"QWEN_BASE_URL=https://qwen.example/compatible-mode/v1\r\n" +
		"DASHSCOPE_API_KEY='fixture#key'\r\nQWEN_MODEL=qwen-file\r\nQWEN_REASONING_EFFORT=high\r\n" +
		"QWEN_MAX_OUTPUT_TOKENS=1000\r\nCONTEXT_SUMMARY_OUTPUT_TOKENS=512\r\n"
	if err := os.WriteFile(path, []byte(file), 0600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		"DATABASE_URL":           "postgres://process/database",
		"QWEN_MAX_OUTPUT_TOKENS": "1500",
		"QWEN_ENABLE_THINKING":   "false",
	}
	cfg, err := loadConfig(path, func(key string) (string, bool) {
		value, ok := env[key]
		return value, ok
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.databaseURL != env["DATABASE_URL"] || cfg.qwenModel != "qwen-file" ||
		cfg.qwenBaseURL != "https://qwen.example/compatible-mode/v1" || cfg.qwenAPIKey != "fixture#key" ||
		cfg.qwenThinking.Enabled || cfg.qwenThinking.Effort != "" ||
		cfg.budget.OutputTokens != 1500 || cfg.budget.SummaryOutputTokens != 512 || cfg.runtimeLocation != nil {
		t.Fatal("应按进程环境、文件、默认值的顺序读取配置")
	}
}

func TestLoadConfigWithoutFile(t *testing.T) {
	env := map[string]string{
		"DATABASE_URL":      "postgres://process/database",
		"QWEN_BASE_URL":     "https://qwen.example/compatible-mode/v1",
		"DASHSCOPE_API_KEY": "fixture",
	}
	cfg, err := loadConfig(filepath.Join(t.TempDir(), ".env"), func(key string) (string, bool) {
		value, ok := env[key]
		return value, ok
	})
	if err != nil || cfg.qwenModel != "qwen4-max" || !cfg.qwenThinking.Enabled || cfg.qwenThinking.Effort != "low" ||
		cfg.budget != workingcontext.DefaultBudget() {
		t.Fatalf("缺少可选文件时应使用进程环境和默认值，错误: %v", err)
	}
}

// 异常文件的报错也不得包含疑似密钥的原文。
func TestLoadConfigMalformedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	const secret = "fixture-secret"
	if err := os.WriteFile(path, []byte("DASHSCOPE_API_KEY='"+secret), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := loadConfig(path, func(string) (string, bool) { return "", false })
	if err == nil || strings.Contains(err.Error(), secret) || !strings.Contains(err.Error(), "格式无效") {
		t.Fatal("格式错误应给出提示并隐藏配置文件内容")
	}
}
