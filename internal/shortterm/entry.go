package shortterm

// Entry 是一个完整 Run 的短期概要。来源由写入路径决定。
type Entry struct {
	RunID    string
	UserSeq  int64
	FinalSeq int64
	Text     string
}
