package postgres

import "context"

// WithDreamLock 使用专用连接持有会话级锁，不在推理期间保持事务。
// 聊天使用正会话 ID，短期概要用其相反数，0 留给全局快照。
func (s *Store) WithDreamLock(ctx context.Context, id int64, run func() error) (bool, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return false, err
	}
	defer closeConnection(ctx, conn)
	var locked bool
	if err := conn.QueryRow(ctx, "SELECT pg_try_advisory_lock($1::bigint)", -id).Scan(&locked); err != nil || !locked {
		return false, err
	}
	// 从队列取出后可能已重置。手动指定会话也遵循相同的短期概要范围。
	if id != 0 {
		err := conn.QueryRow(ctx, `SELECT c.id FROM conversations c WHERE c.id=$1 AND `+activeConversation, id).Scan(&id)
		if err != nil {
			return true, conversationError(err)
		}
	}
	return true, run()
}

// HasPendingMemories 只检查全局游标后是否有记忆，空闲时不加载快照树。
func (s *Store) HasPendingMemories(ctx context.Context) (bool, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return false, err
	}
	defer closeConnection(ctx, conn)
	var pending bool
	err = conn.QueryRow(ctx, `SELECT EXISTS (
		SELECT FROM memories WHERE id > s.through_memory_id
	) FROM user_snapshot s WHERE singleton`).Scan(&pending)
	return pending, err
}

const pendingShortTerm = `
	SELECT c.id FROM conversations c
	LEFT JOIN short_term_progress st ON st.conversation_id = c.id
	JOIN LATERAL (
		SELECT final.created_at, final.seq <= coalesce(st.through_seq, 0) AS backfill
		FROM messages final
		WHERE final.conversation_id = c.id AND final.kind = 'assistant_final'
			AND (final.seq > coalesce(st.through_seq, 0) OR NOT EXISTS (
				SELECT 1 FROM short_term_entries e WHERE e.conversation_id = c.id
					AND e.run_id = final.run_id AND e.source = 'dreaming'
			))
		ORDER BY final.seq DESC LIMIT 1
	) AS pending ON true
	WHERE ` + activeConversation + `
	ORDER BY pending.backfill, pending.created_at, c.id LIMIT $1`

// PendingConversations 优先调度有新增轮次的会话。
// 短期队列也会捡起游标之前新纳入的缺口。
func (s *Store) PendingConversations(ctx context.Context, limit int) ([]int64, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer closeConnection(ctx, conn)
	rows, err := conn.Query(ctx, pendingShortTerm, limit)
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
