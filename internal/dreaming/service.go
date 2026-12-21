package dreaming

import (
	"context"
	"sync"
	"time"
)

// Schedule 仅为选中的常驻任务设置间隔，零值表示未选择该任务。
type Schedule struct {
	ShortTerm time.Duration
	Snapshot  time.Duration
}

// Serve 立即启动各自的轮询循环。使用 Jobs 副本，单次入口仍会报告锁冲突。
func (j Jobs) Serve(ctx context.Context, schedule Schedule, logf func(string, ...any)) {
	j.skipBusy = true
	var wg sync.WaitGroup
	start := func(name string, interval time.Duration, run func(context.Context) error) {
		if interval <= 0 {
			return
		}
		logf("Dreaming %s 已启动，检查间隔 %s", name, interval)
		wg.Go(func() {
			poll(ctx, interval, run, func(err error, delay time.Duration) {
				logf("Dreaming %s 失败，%s 后重试: %v", name, delay, err)
			})
		})
	}
	start("short-term", schedule.ShortTerm, j.RunShortTerm)
	start("snapshot", schedule.Snapshot, j.RunSnapshot)
	wg.Wait()
}

// poll 在每次执行结束后才计时，避免慢任务堆积。恢复成功后回到正常间隔。
func poll(ctx context.Context, interval time.Duration, run func(context.Context) error, report func(error, time.Duration)) {
	delay := interval
	for ctx.Err() == nil {
		err := run(ctx)
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			delay = interval
		} else {
			// 长于五分钟的自定义周期保持原值，避免报错反而提高调用频率。
			if delay < 5*time.Minute {
				delay = min(2*delay, 5*time.Minute)
			}
			report(err, delay)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}
