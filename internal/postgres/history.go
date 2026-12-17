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
	rows, err := j.conn.Query(ctx, `SELECT run_id, seq, created_at FROM messages
 WHERE conversation_id=$1 AND kind='assistant_final' AND seq<$2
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
	rows, err := j.conn.Query(ctx, `SELECT e.run_id,e.final_seq,e.summary,e.source,m.created_at
 FROM short_term_entries e JOIN messages m ON m.conversation_id=e.conversation_id AND m.seq=e.final_seq
 WHERE e.conversation_id=$1 AND e.final_seq<$2 ORDER BY e.final_seq DESC LIMIT $3`, j.conversationID, j.historyBefore(before), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []shortterm.Entry
	for rows.Next() {
		var e shortterm.Entry
		if err := rows.Scan(&e.RunID, &e.FinalSeq, &e.Text, &e.Source, &e.CompletedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
