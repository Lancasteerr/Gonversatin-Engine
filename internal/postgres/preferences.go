package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"gonversatin/internal/conversation"
)

func readPreferences(ctx context.Context, db memoryReader, id int64) (int64, []conversation.Preference, error) {
	var through int64
	var values []byte
	err := db.QueryRow(ctx, `SELECT through_seq, preferences FROM preference_snapshots WHERE conversation_id = $1`, id).
		Scan(&through, &values)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, nil
	}
	if err != nil {
		return 0, nil, err
	}
	var preferences []conversation.Preference
	err = json.Unmarshal(values, &preferences)
	return through, preferences, err
}

func (j *journal) Preferences(ctx context.Context) ([]conversation.Preference, error) {
	_, preferences, err := readPreferences(ctx, j.conn, j.conversationID)
	return preferences, err
}

func (s *Store) PreferenceBatch(ctx context.Context, id int64, limit int) (int64, []conversation.Preference, []conversation.Turn, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return 0, nil, nil, err
	}
	defer closeConnection(ctx, conn)
	previous, old, err := readPreferences(ctx, conn, id)
	if err != nil {
		return 0, nil, nil, err
	}
	turns, err := readTurns(ctx, conn, id, previous, 0, limit, false)
	return previous, old, turns, err
}

// PublishPreferences 以旧游标校验并发，快照和游标在同一条语句中更新。
func (s *Store) PublishPreferences(ctx context.Context, id, previous, next int64, preferences []conversation.Preference) (bool, error) {
	if next <= previous {
		return false, errors.New("偏好游标必须向前推进")
	}
	conn, err := s.connect(ctx)
	if err != nil {
		return false, err
	}
	defer closeConnection(ctx, conn)
	if preferences == nil {
		preferences = []conversation.Preference{}
	}
	values, err := json.Marshal(preferences)
	if err != nil {
		return false, err
	}
	var tag pgconn.CommandTag
	if previous == 0 {
		tag, err = conn.Exec(ctx, `INSERT INTO preference_snapshots (conversation_id, through_seq, preferences)
			VALUES ($1, $2, $3::jsonb) ON CONFLICT (conversation_id) DO NOTHING`, id, next, values)
	} else {
		tag, err = conn.Exec(ctx, `UPDATE preference_snapshots SET through_seq = $2, preferences = $3::jsonb
			WHERE conversation_id = $1 AND through_seq = $4`, id, next, values, previous)
	}
	return err == nil && tag.RowsAffected() == 1, err
}
