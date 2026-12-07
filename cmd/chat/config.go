package main

import (
	"fmt"
	"time"

	"gonversatin/internal/settings"
	"gonversatin/internal/workingcontext"
)

type config struct {
	databaseURL     string
	qwenBaseURL     string
	qwenAPIKey      string
	qwenModel       string
	budget          workingcontext.Budget
	recent          bool
	windowRuns      int
	shortTokens     int
	runtimeLocation *time.Location
	metrics         bool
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
	if cfg.recent, err = settings.Bool(lookup, "CONTEXT_MEMORY_ENABLED", true); err != nil {
		return cfg, err
	}
	if cfg.recent {
		if cfg.windowRuns, err = settings.WindowRuns(lookup); err != nil {
			return cfg, err
		}
		if cfg.shortTokens, err = settings.Int(lookup, "CONTEXT_SHORT_TERM_TOKENS", 2400); err != nil {
			return cfg, err
		}
		if cfg.shortTokens <= 0 || cfg.windowRuns < cfg.budget.KeepRecentRuns {
			return cfg, fmt.Errorf("短期概要预算必须为正，窗口必须容纳近期原文")
		}
	}
	if cfg.runtimeLocation, err = settings.RuntimeLocation(lookup); err != nil {
		return cfg, err
	}
	cfg.metrics, err = settings.Bool(lookup, "CONTEXT_METRICS_ENABLED", false)
	return cfg, err
}
