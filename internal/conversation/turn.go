package conversation

import "time"

// Turn 是已提交的完整交互，只给记忆作业提供用户消息和最终回复。
type Turn struct {
	RunID       string
	UserSeq     int64
	FinalSeq    int64
	CompletedAt time.Time
	User        string
	Reply       string
}

// Plan 是由业务维护的时效计划，组装器只读取当前有效的记录。
type Plan struct {
	Key       string
	Text      string
	ExpiresAt time.Time
}
