package dreaming

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// 使用虚拟时钟验证慢作业结束后才计时、退避上限及恢复后的间隔。
func TestPollTiming(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		start := time.Now()
		calls, reports := 0, 0
		poll(ctx, time.Minute, func(context.Context) error {
			expected := []int{0, 4, 10, 17, 20}
			if got := time.Since(start); got != time.Duration(expected[calls])*time.Minute {
				t.Fatalf("第 %d 次唤醒时间错误: %s", calls+1, got)
			}
			calls++
			time.Sleep(2 * time.Minute)
			if calls <= 3 {
				return errors.New("模拟推理失败")
			}
			if calls == 5 {
				cancel()
			}
			return nil
		}, func(error, time.Duration) { reports++ })
		if calls != 5 || reports != 3 {
			t.Fatal(calls, reports)
		}
	})
}

type slowQueue struct {
	Store
	snapshots int
}

func (q *slowQueue) PendingConversations(ctx context.Context, limit int) ([]int64, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}
func (q *slowQueue) HasPendingMemories(context.Context) (bool, error) {
	q.snapshots++
	return false, nil
}

// 短期查询阻塞时快照仍能轮询，退出同时打断查询和休眠。
func TestServeIndependentLoops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		queue := &slowQueue{}
		jobs := Jobs{store: queue}
		done := make(chan struct{})
		go func() {
			defer close(done)
			jobs.Serve(ctx, Schedule{ShortTerm: time.Second, Snapshot: time.Second}, t.Logf)
		}()
		time.Sleep(2500 * time.Millisecond)
		cancel()
		<-done
		if queue.snapshots != 3 {
			t.Fatal(queue.snapshots)
		}
	})
}
