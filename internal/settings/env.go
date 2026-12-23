package settings

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"gonversatin/internal/qwen"

	"github.com/joho/godotenv"
)

// Lookup 优先使用进程环境，文件作为后备。
type Lookup func(string) (string, bool)

func Read(path string, lookupEnv Lookup) (Lookup, error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("读取配置文件: %w", err)
	}
	// 支持带 UTF-8 BOM 的 Windows 文件。错误不携带文件内容。
	values, err := godotenv.UnmarshalBytes(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	if err != nil {
		return nil, fmt.Errorf("配置文件 %s 格式无效，请检查变量赋值和引号", path)
	}
	return func(name string) (string, bool) {
		if value, ok := lookupEnv(name); ok {
			return value, true
		}
		value, ok := values[name]
		return value, ok
	}, nil
}

type Services struct {
	DatabaseURL  string
	QwenBaseURL  string
	QwenAPIKey   string
	QwenModel    string
	QwenThinking qwen.Thinking
}

func LoadServices(lookup Lookup) (Services, error) {
	var out Services
	for _, field := range []struct {
		name  string
		value *string
	}{
		{"DATABASE_URL", &out.DatabaseURL}, {"QWEN_BASE_URL", &out.QwenBaseURL}, {"DASHSCOPE_API_KEY", &out.QwenAPIKey},
	} {
		value, _ := lookup(field.name)
		if strings.TrimSpace(value) == "" {
			return out, fmt.Errorf("需要配置 %s", field.name)
		}
		*field.value = value
	}
	out.QwenModel, _ = lookup("QWEN_MODEL")
	if out.QwenModel == "" {
		out.QwenModel = "qwen4-max"
	}
	// 通过同一入口配置聊天、短期概要和快照整理，关闭思考时忽略强度。
	enabled, err := Bool(lookup, "QWEN_ENABLE_THINKING", true)
	if err != nil {
		return out, err
	}
	if enabled {
		effort, _ := lookup("QWEN_REASONING_EFFORT")
		effort = strings.ToLower(strings.TrimSpace(effort))
		switch effort {
		case "":
			effort = "low"
		case "minimal", "low", "medium", "high", "xhigh", "max":
		default:
			return out, errors.New("QWEN_REASONING_EFFORT 必须是 minimal、low、medium、high、xhigh 或 max")
		}
		out.QwenThinking = qwen.Thinking{Enabled: true, Effort: effort}
	}
	return out, nil
}

func Int(lookup Lookup, name string, fallback int) (int, error) {
	if value, ok := lookup(name); ok {
		number, err := strconv.Atoi(value)
		if err != nil {
			return 0, fmt.Errorf("%s 必须是整数", name)
		}
		return number, nil
	}
	return fallback, nil
}

func Bool(lookup Lookup, name string, fallback bool) (bool, error) {
	if value, ok := lookup(name); ok {
		enabled, err := strconv.ParseBool(value)
		if err != nil {
			return false, fmt.Errorf("%s 必须是布尔值", name)
		}
		return enabled, nil
	}
	return fallback, nil
}
