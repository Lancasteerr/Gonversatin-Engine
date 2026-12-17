package postgres

import (
	"context"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
)

// 历史分页使用开区间，首页以当前 Run 开始时的序号为界。
func (j *journal) historyBefore(before int64) int64 {
	if before == 0 {
		return j.startSeq
	}
	return before
}

// RunPage 只读完成轮次的标识，原文由 RawRuns 批量读取。
func (j *journal) RunPage(ctx context.Context, before int64, limit int) ([]conversation.Turn, error) {
	rows, err := j.conn.Query(ctx, `
		SELECT run_id, seq, created_at FROM messages
		WHERE conversation_id = $1 AND kind = 'assistant_final' AND seq < $2
		ORDER BY seq DESC LIMIT $3`, j.conversationID, j.historyBefore(before), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var turns []conversation.Turn
	for rows.Next() {
		var t conversation.Turn
		if err := rows.Scan(&t.RunID, &t.FinalSeq, &t.CompletedAt); err != nil {
			return nil, err
		}
		turns = append(turns, t)
	}
	return turns, rows.Err()
}

// SummaryPage 直接从概要索引向前翻页，缺失的轮次不会阻断读取。
func (j *journal) SummaryPage(ctx context.Context, before int64, limit int) ([]shortterm.Entry, error) {
	// 同时约束连接两侧，避免深分页时消息索引从最新记录重新扫描。
	return j.readEntries(ctx, ` AND e.final_seq < $2 AND m.seq < $2 ORDER BY e.final_seq DESC LIMIT $3`, j.historyBefore(before), limit)
}

// ReadShortTerm 用于临时补齐后的重读，以及原文因空间不足降级时的查找。
func (j *journal) ReadShortTerm(ctx context.Context, ids []string) ([]shortterm.Entry, error) {
	return j.readEntries(ctx, ` AND e.run_id = ANY($2::text[]) ORDER BY e.final_seq`, ids)
}

// 只拼接上面两处固定查询条件，所有数据均通过参数传入。
func (j *journal) readEntries(ctx context.Context, condition string, values ...any) ([]shortterm.Entry, error) {
	rows, err := j.conn.Query(ctx, `
		SELECT e.run_id, e.user_seq, e.final_seq, e.summary, e.source, m.created_at
		FROM short_term_entries e JOIN messages m ON m.conversation_id = e.conversation_id AND m.seq = e.final_seq
		WHERE e.conversation_id = $1`+condition, append([]any{j.conversationID}, values...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []shortterm.Entry
	for rows.Next() {
		var e shortterm.Entry
		if err := rows.Scan(&e.RunID, &e.UserSeq, &e.FinalSeq, &e.Text, &e.Source, &e.CompletedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
