package shortterm

import "time"

// Entry 是一个完整 Run 的短期概要。来源由写入路径决定。
type Entry struct {
	CompletedAt time.Time // 注入概要时使用原轮次的完成时间。
	RunID       string
	UserSeq     int64
	FinalSeq    int64
	Text        string
	Source      string
}

const (
	DreamingSource    = "dreaming"
	ProvisionalSource = "provisional"
	DefaultEntryBytes = 240
)

// Progress 区分同一游标上的补录发布与游标向前推进。
type Progress struct {
	ThroughSeq int64
	Version    int64
}
