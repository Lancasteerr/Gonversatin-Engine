package chat

import (
	"time"

	"gonversatin/internal/qwen"
	"gonversatin/internal/settings"
	"gonversatin/internal/workingcontext"
)

type config struct {
	databaseURL      string
	qwenBaseURL      string
	qwenAPIKey       string
	qwenModel        string
	qwenThinking     qwen.Thinking
	budget           workingcontext.Budget
	runtimeLocation  *time.Location
	snapshotLocation *time.Location
}

// parseConfig 只处理聊天配置，普通 CLI 无需校验常驻作业的间隔。
func parseConfig(lookup settings.Lookup) (config, error) {
	services, err := settings.LoadServices(lookup)
	if err != nil {
		return config{}, err
	}
	cfg := config{
		databaseURL: services.DatabaseURL, qwenBaseURL: services.QwenBaseURL,
		qwenAPIKey: services.QwenAPIKey, qwenModel: services.QwenModel,
		qwenThinking: services.QwenThinking,
	}
	if cfg.budget, err = settings.Budget(lookup); err != nil {
		return cfg, err
	}
	cfg.snapshotLocation, err = settings.Location(lookup)
	if err != nil {
		return cfg, err
	}
	enabled, err := settings.Bool(lookup, "CONTEXT_RUNTIME_CONTEXT_ENABLED", false)
	if enabled {
		cfg.runtimeLocation = cfg.snapshotLocation
	}
	return cfg, err
}
