package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"gonversatin/internal/snapshot"
)

// 快照与游标始终从同一行读取；没有发布过的账号由迁移提供空树。
func readSnapshot(ctx context.Context, db memoryReader) (int64, snapshot.Tree, error) {
	var cursor int64
	var nodes snapshot.Tree
	err := db.QueryRow(ctx, `SELECT through_memory_id,nodes FROM user_snapshot WHERE singleton`).Scan(&cursor, &nodes)
	return cursor, nodes, err
}

func (j *journal) Snapshot(ctx context.Context) (snapshot.Tree, error) {
	_, tree, err := readSnapshot(ctx, j.conn)
	return tree, err
}

// DreamBatch 只取已提交的新记忆。读取连接在推理前归还，作业锁由独立连接持有。
func (s *Store) DreamBatch(ctx context.Context, limit int) (int64, snapshot.Tree, []snapshot.Memory, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return 0, nil, nil, err
	}
	defer closeConnection(ctx, conn)
	cursor, tree, err := readSnapshot(ctx, conn)
	if err != nil {
		return 0, nil, nil, err
	}
	rows, err := conn.Query(ctx, `SELECT id, content, observed_at FROM memories WHERE id>$1 ORDER BY id LIMIT $2`, cursor, limit)
	if err != nil {
		return 0, nil, nil, err
	}
	defer rows.Close()
	var batch []snapshot.Memory
	for rows.Next() {
		var m snapshot.Memory
		if err = rows.Scan(&m.ID, &m.Content, &m.ObservedAt); err != nil {
			return 0, nil, nil, err
		}
		batch = append(batch, m)
	}
	return cursor, tree, batch, rows.Err()
}

// PublishSnapshot 用旧游标做并发检查。nil 表示本批无需修改树，空数组则表示删光了所有节点。
func (s *Store) PublishSnapshot(ctx context.Context, previous, next int64, nodes snapshot.Tree) (bool, error) {
	if next <= previous {
		return false, errors.New("记忆游标必须向前推进")
	}
	var value any
	if nodes != nil {
		data, err := json.Marshal(nodes)
		if err != nil {
			return false, err
		}
		value = string(data)
	}
	conn, err := s.connect(ctx)
	if err != nil {
		return false, err
	}
	defer closeConnection(ctx, conn)
	tag, err := conn.Exec(ctx, `UPDATE user_snapshot SET through_memory_id=$2, nodes=coalesce($3::jsonb,nodes)
  WHERE singleton AND through_memory_id=$1`, previous, next, value)
	return err == nil && tag.RowsAffected() == 1, err
}

// PublishedSnapshot 只读已发布版本，不需要会话锁，也不获取待整理的记忆。
func (s *Store) PublishedSnapshot(ctx context.Context) (snapshot.Tree, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer closeConnection(ctx, conn)
	_, tree, err := readSnapshot(ctx, conn)
	return tree, err
}
