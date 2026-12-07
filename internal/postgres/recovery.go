package postgres

import (
	"context"

	"gonversatin/internal/conversation"
)

// InterruptedRun 独立读取刚中断的 Run，按完整工具批次保留执行证据。
func (j *journal) InterruptedRun(ctx context.Context) ([]conversation.Message, error) {
	rows, err := j.conn.Query(ctx, `
		WITH prior AS (
			SELECT run_id, kind FROM messages WHERE conversation_id = $1 AND seq = $2
		), calls AS (
			SELECT m.seq FROM messages AS m JOIN prior ON m.run_id = prior.run_id
			WHERE m.conversation_id = $1 AND prior.kind <> 'assistant_final'
				AND m.kind = 'assistant_tool_calls'
				AND jsonb_array_length(m.content->'tool_calls') <= 64
			ORDER BY m.seq DESC LIMIT 8
		), recovery AS (
			SELECT m.seq, m.run_id, m.kind, m.content
			FROM messages AS m JOIN calls ON m.seq = calls.seq OR m.assistant_seq = calls.seq
			WHERE m.conversation_id = $1
		)
		SELECT seq, run_id, kind, content FROM recovery ORDER BY seq`, j.conversationID, j.startSeq-1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return decodeMessages(rows)
}
