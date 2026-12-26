package postgres

import (
	"context"
	"strings"
	"time"
)

// ConversationSummary 的时间和 ID 共同确定列表位置，不需要写入额外的标题或时间列。
type ConversationSummary struct {
	ID        int64
	Title     string
	UpdatedAt time.Time
}

// Conversations 分别定位首条提问和最后事件，保留已提交提问但尚无回答的会话。
func (s *Store) Conversations(ctx context.Context, before *time.Time, beforeID int64, limit int) ([]ConversationSummary, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer closeConnection(ctx, conn)
	rows, err := conn.Query(ctx, `
 SELECT c.id, left(btrim(first_input.body, E' \n\r\t'), 48), last_event.created_at
 FROM conversations c
 CROSS JOIN LATERAL (
   SELECT content->>'text' AS body FROM messages
   WHERE conversation_id=c.id AND kind='user' ORDER BY seq LIMIT 1
 ) first_input
 CROSS JOIN LATERAL (
   SELECT created_at FROM messages WHERE conversation_id=c.id ORDER BY seq DESC LIMIT 1
 ) last_event
 WHERE c.doll_id IS NULL AND ($1::timestamptz IS NULL OR (last_event.created_at,c.id)<($1,$2))
 ORDER BY last_event.created_at DESC,c.id DESC LIMIT $3`, before, beforeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ConversationSummary
	for rows.Next() {
		var item ConversationSummary
		if err := rows.Scan(&item.ID, &item.Title, &item.UpdatedAt); err != nil {
			return nil, err
		}
		item.Title = strings.Join(strings.Fields(item.Title), " ")
		item.UpdatedAt = item.UpdatedAt.UTC()
		out = append(out, item)
	}
	return out, rows.Err()
}
