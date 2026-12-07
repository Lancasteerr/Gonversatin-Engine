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

// Preference 的来源序号指向原始用户消息。
type Preference struct {
	Key       string `json:"key"`
	Text      string `json:"text"`
	SourceSeq int64  `json:"source_seq"`
}
