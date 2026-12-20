package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"gonversatin/internal/conversation"
)

// Finish 仅在本轮有记忆时开启事务。输入与工具事件已独立提交，中断后仍可恢复。
func (j *journal) Finish(ctx context.Context, reply conversation.Message, userSeq int64, memories []string) (int64, error) {
	if len(memories) == 0 {
		return j.Append(ctx, reply)
	}
	body, err := json.Marshal(reply)
	if err != nil {
		return 0, err
	}
	tx, err := j.conn.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	seq := j.nextSeq
	if _, err = tx.Exec(ctx, insertMessage, j.conversationID, seq, reply.RunID, reply.Kind, string(body)); err != nil {
		return 0, err
	}

	// 分配自增 ID 前串行化追加，持锁到提交，防止游标越过尚未提交的小序号。普通读取不阻塞。
	if _, err = tx.Exec(ctx, "LOCK TABLE memories IN SHARE ROW EXCLUSIVE MODE"); err != nil {
		return 0, err
	}
	tag, err := tx.Exec(ctx, `INSERT INTO memories (content, conversation_id, source_seq, observed_at)
  SELECT item, m.conversation_id, m.seq, m.created_at
  FROM messages m CROSS JOIN unnest($4::text[]) WITH ORDINALITY AS t(item, n)
  WHERE m.conversation_id=$1 AND m.seq=$2 AND m.run_id=$3 AND m.kind='user'
  ORDER BY n`, j.conversationID, userSeq, reply.RunID, memories)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() != int64(len(memories)) {
		return 0, errors.New("记忆来源与当前用户消息不匹配")
	}
	if err = tx.Commit(ctx); err != nil {
		return 0, err
	}
	j.nextSeq++
	return seq, nil
}
