package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"gonversatin/internal/conversation"
)

// memoryReader 允许窗口查询在只读连接和发布事务中共用。
type memoryReader interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// windowStart 返回最近 window 个最终回复的最早序号。查询通过局部索引有界执行。
func windowStart(ctx context.Context, db memoryReader, id int64, window int) (int64, error) {
	var first int64
	err := db.QueryRow(ctx, `
		SELECT coalesce(min(seq), 0) FROM (
			SELECT seq FROM messages WHERE conversation_id = $1 AND kind = 'assistant_final'
			ORDER BY seq DESC LIMIT $2
		) AS recent`, id, window).Scan(&first)
	return first, err
}

// readTurns 按最终回复序号顺序读取完整交互。历史超长文本仅截取整理所需的输入。
func readTurns(ctx context.Context, db memoryReader, id, after, first int64, limit int, backfill bool) ([]conversation.Turn, error) {
	rows, err := db.Query(ctx, `
		SELECT final.run_id, original.seq, final.seq, final.created_at,
			left(coalesce(original.content->>'text', ''), 8192), left(coalesce(final.content->>'text', ''), 8192)
		FROM messages AS final
		JOIN LATERAL (
			SELECT seq, content FROM messages
			WHERE conversation_id = final.conversation_id AND run_id = final.run_id
				AND kind = 'user' AND seq < final.seq ORDER BY seq LIMIT 1
		) AS original ON true
		WHERE final.conversation_id = $1 AND final.kind = 'assistant_final'
			AND final.seq >= $3
			AND (final.seq > $2 OR ($5 AND NOT EXISTS (
				SELECT 1 FROM short_term_entries AS st WHERE st.conversation_id = final.conversation_id
					AND st.run_id = final.run_id AND st.source = 'dreaming'
			)))
		ORDER BY final.seq LIMIT $4`, id, after, first, limit, backfill)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTurns(rows)
}

// MissingTurns 仅为可进入概要区的近期缺口读取压缩输入，升序交给前台补齐。
func (j *journal) MissingTurns(ctx context.Context, after, before int64, limit int) ([]conversation.Turn, error) {
	rows, err := j.conn.Query(ctx, `
 WITH gaps AS (
 SELECT seq,run_id,created_at,content FROM messages m
 WHERE conversation_id=$1 AND kind='assistant_final' AND seq>$2 AND seq<$3
 AND NOT EXISTS (SELECT 1 FROM short_term_entries e WHERE e.conversation_id=$1 AND e.run_id=m.run_id)
 ORDER BY seq DESC LIMIT $4
 )
 SELECT g.run_id,u.seq,g.seq,g.created_at,left(coalesce(u.content->>'text',''),8192),left(coalesce(g.content->>'text',''),8192)
 FROM gaps g JOIN LATERAL (
 SELECT seq,content FROM messages WHERE conversation_id=$1 AND run_id=g.run_id
 AND kind='user' AND seq<g.seq ORDER BY seq LIMIT 1
 ) u ON true ORDER BY g.seq`, j.conversationID, after, j.historyBefore(before), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTurns(rows)
}

func scanTurns(rows pgx.Rows) ([]conversation.Turn, error) {
	var turns []conversation.Turn
	for rows.Next() {
		var turn conversation.Turn
		if err := rows.Scan(&turn.RunID, &turn.UserSeq, &turn.FinalSeq, &turn.CompletedAt, &turn.User, &turn.Reply); err != nil {
			return nil, err
		}
		turns = append(turns, turn)
	}
	return turns, rows.Err()
}

func (j *journal) RecentTurns(ctx context.Context, window int) ([]conversation.Turn, error) {
	first, err := windowStart(ctx, j.conn, j.conversationID, window)
	if err != nil {
		return nil, err
	}
	return readTurns(ctx, j.conn, j.conversationID, 0, first, window, false)
}

// RawRuns 只读取组装器考虑保留的完整 Run，由调用者选择是否注入。
func (j *journal) RawRuns(ctx context.Context, ids []string) ([]conversation.Message, error) {
	rows, err := j.conn.Query(ctx, `
		SELECT seq, run_id, kind, content FROM messages
		WHERE conversation_id = $1 AND run_id = ANY($2::text[]) ORDER BY seq`, j.conversationID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return decodeMessages(rows)
}

func decodeMessages(rows pgx.Rows) ([]conversation.Message, error) {
	var messages []conversation.Message
	for rows.Next() {
		var message conversation.Message
		var kind string
		var content []byte
		if err := rows.Scan(&message.Seq, &message.RunID, &kind, &content); err != nil {
			return nil, err
		}
		message.Kind = conversation.Kind(kind)
		if err := json.Unmarshal(content, &message); err != nil {
			return nil, fmt.Errorf("解码消息 %d: %w", message.Seq, err)
		}
		messages = append(messages, message)
	}
	return messages, rows.Err()
}
