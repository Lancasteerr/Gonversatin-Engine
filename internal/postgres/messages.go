package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"gonversatin/internal/conversation"
	"gonversatin/internal/workingcontext"
)

type journal struct {
	conn           *pgx.Conn
	conversationID int64
	nextSeq        int64
}

// Load 按真实消息序号读取持久化历史，包含中断 Run 已提交的消息。
func (j *journal) Load(ctx context.Context) (workingcontext.History, error) {
	summary, err := j.loadSummary(ctx)
	if err != nil {
		return workingcontext.History{}, err
	}
	rows, err := j.conn.Query(ctx, `
		SELECT seq, run_id, kind, content FROM messages
		WHERE conversation_id = $1 AND seq > $2 ORDER BY seq`, j.conversationID, summary.CompactedUntilSeq)
	if err != nil {
		return workingcontext.History{}, err
	}
	defer rows.Close()
	history := workingcontext.History{Summary: summary}
	for rows.Next() {
		var message conversation.Message
		var kind string
		var content []byte
		if err := rows.Scan(&message.Seq, &message.RunID, &kind, &content); err != nil {
			return workingcontext.History{}, err
		}
		message.Kind = conversation.Kind(kind)
		if err := json.Unmarshal(content, &message); err != nil {
			return workingcontext.History{}, fmt.Errorf("解码消息 %d: %w", message.Seq, err)
		}
		history.Messages = append(history.Messages, message)
	}
	return history, rows.Err()
}

// Append 单条提交。assistant 消息和整份 pending 列表位于同一个 JSONB 事件。
func (j *journal) Append(ctx context.Context, message conversation.Message) (int64, error) {
	content, err := json.Marshal(message)
	if err != nil {
		return 0, err
	}
	seq := j.nextSeq
	_, err = j.conn.Exec(ctx, `
		INSERT INTO messages (conversation_id, seq, run_id, kind, content)
		VALUES ($1, $2, $3, $4, $5::jsonb)`, j.conversationID, seq, message.RunID, string(message.Kind), content)
	if err != nil {
		return 0, err
	}
	j.nextSeq++
	return seq, nil
}
