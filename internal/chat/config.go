package chat

import (
	"time"

	"gonversatin/internal/settings"
	"gonversatin/internal/workingcontext"
)

type config struct {
	databaseURL      string
	qwenBaseURL      string
	qwenAPIKey       string
	qwenModel        string
	budget           workingcontext.Budget
	runtimeLocation  *time.Location
	snapshotLocation *time.Location
}

// loadConfig 先查进程环境，再查 .env；解析文件时不改写进程环境。
func loadConfig(path string, lookupEnv func(string) (string, bool)) (config, error) {
	lookup, err := settings.Read(path, lookupEnv)
	if err != nil {
		return config{}, err
	}
	services, err := settings.LoadServices(lookup)
	if err != nil {
		return config{}, err
	}
	cfg := config{
		databaseURL: services.DatabaseURL, qwenBaseURL: services.QwenBaseURL,
		qwenAPIKey: services.QwenAPIKey, qwenModel: services.QwenModel,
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
