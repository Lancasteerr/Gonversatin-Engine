package settings

import (
	"fmt"
	"time"

	"gonversatin/internal/dreaming"
)

// Dreaming 只读取所选常驻任务的间隔，单次作业和普通聊天无需这些配置。
func Dreaming(lookup Lookup, job string) (dreaming.Schedule, error) {
	var schedule dreaming.Schedule
	var err error
	if job == "all" || job == "short-term" {
		schedule.ShortTerm, err = interval(lookup, "DREAMING_SHORT_TERM_INTERVAL", 30*time.Second)
		if err != nil {
			return schedule, err
		}
	}
	if job == "all" || job == "snapshot" {
		schedule.Snapshot, err = interval(lookup, "DREAMING_SNAPSHOT_INTERVAL", 2*time.Minute)
	}
	return schedule, err
}

func interval(lookup Lookup, name string, fallback time.Duration) (time.Duration, error) {
	raw, ok := lookup(name)
	if !ok {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s 必须是正时间间隔，例如 30s 或 2m", name)
	}
	return d, nil
}
