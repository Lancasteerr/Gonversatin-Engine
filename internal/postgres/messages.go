package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"gonversatin/internal/conversation"
)

type journal struct {
	conn           *pgx.Conn
	conversationID int64
	startSeq       int64
	nextSeq        int64
}

const insertMessage = `
		INSERT INTO messages (conversation_id, seq, run_id, kind, content)
		VALUES ($1, $2, $3, $4, $5::jsonb)`

// Append 单条提交。assistant 消息和整份 pending 列表位于同一个 JSONB 事件。
func (j *journal) Append(ctx context.Context, message conversation.Message) (int64, error) {
	content, err := json.Marshal(message)
	if err != nil {
		return 0, err
	}
	seq := j.nextSeq
	_, err = j.conn.Exec(ctx, insertMessage, j.conversationID, seq, message.RunID, string(message.Kind), content)
	if err != nil {
		return 0, err
	}
	j.nextSeq++
	return seq, nil
}
