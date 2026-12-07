package postgres

import "context"

const pendingShortTerm = `
	SELECT c.id FROM conversations c
	LEFT JOIN short_term_progress st ON st.conversation_id = c.id
	JOIN LATERAL (
		SELECT final.created_at FROM (
			SELECT seq, run_id, created_at FROM messages WHERE conversation_id = c.id AND kind = 'assistant_final'
			ORDER BY seq DESC LIMIT $1
		) AS final
		WHERE final.seq > coalesce(st.through_seq, 0) OR NOT EXISTS (
			SELECT 1 FROM short_term_entries e WHERE e.conversation_id = c.id
				AND e.run_id = final.run_id AND e.source = 'dreaming'
		)
		ORDER BY final.seq LIMIT 1
	) AS pending ON true
	ORDER BY pending.created_at, c.id LIMIT $2`

const pendingPreferences = `
	SELECT c.id FROM conversations c
	LEFT JOIN preference_snapshots ps ON ps.conversation_id = c.id
	JOIN LATERAL (
		SELECT created_at FROM messages
		WHERE conversation_id = c.id AND kind = 'assistant_final'
			AND seq > coalesce(ps.through_seq, 0)
		ORDER BY seq LIMIT 1
	) AS pending ON true
	ORDER BY pending.created_at, c.id LIMIT $1`

// PendingConversations 按最久未推进的待处理最终回复选择批次。
// 窗口扩展后，短期队列也会捡起游标之前新纳入的缺口。
func (s *Store) PendingConversations(ctx context.Context, preferences bool, window, limit int) ([]int64, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer closeConnection(ctx, conn)
	query, args := pendingShortTerm, []any{window, limit}
	if preferences {
		query, args = pendingPreferences, []any{limit}
	}
	rows, err := conn.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
