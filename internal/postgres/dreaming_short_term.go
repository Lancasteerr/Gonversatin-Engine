package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
)

// ShortTermBatch 从游标及窗口下界之后读原文，临时条目不改变后台任务范围。
func (s *Store) ShortTermBatch(ctx context.Context, id int64, window, limit int) (shortterm.Progress, []conversation.Turn, error) {
	var previous shortterm.Progress
	conn, err := s.connect(ctx)
	if err != nil {
		return previous, nil, err
	}
	defer closeConnection(ctx, conn)
	err = conn.QueryRow(ctx, `SELECT through_seq, version FROM short_term_progress WHERE conversation_id = $1`, id).
		Scan(&previous.ThroughSeq, &previous.Version)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return previous, nil, err
	}
	first, err := windowStart(ctx, conn, id, window)
	if err != nil {
		return previous, nil, err
	}
	turns, err := readTurns(ctx, conn, id, previous.ThroughSeq, first, limit, true)
	return previous, turns, err
}

// PublishShortTerm 以旧版本为前提。回填旧轮次只更新版本，游标维持原值。
func (s *Store) PublishShortTerm(ctx context.Context, id int64, previous shortterm.Progress, window int, entries []shortterm.Entry) (bool, error) {
	if len(entries) == 0 {
		return false, errors.New("发布短期概要需要完整批次")
	}
	conn, err := s.connect(ctx)
	if err != nil {
		return false, err
	}
	defer closeConnection(ctx, conn)
	var won bool
	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		next := max(previous.ThroughSeq, entries[len(entries)-1].FinalSeq)
		var tag pgconn.CommandTag
		var err error
		if previous.Version == 0 {
			tag, err = tx.Exec(ctx, `INSERT INTO short_term_progress (conversation_id, through_seq, version)
				VALUES ($1, $2, 1) ON CONFLICT (conversation_id) DO NOTHING`, id, next)
		} else {
			tag, err = tx.Exec(ctx, `UPDATE short_term_progress SET through_seq = $2, version = version + 1
				WHERE conversation_id = $1 AND version = $3`, id, next, previous.Version)
		}
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		won = true
		return publishShortTermEntries(ctx, tx, id, window, entries)
	})
	return won && err == nil, err
}

func publishShortTermEntries(ctx context.Context, tx pgx.Tx, id int64, window int, entries []shortterm.Entry) error {
	first, err := windowStart(ctx, tx, id, window)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM short_term_entries WHERE conversation_id = $1 AND final_seq < $2`, id, first); err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.FinalSeq < first {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO short_term_entries (conversation_id, run_id, user_seq, final_seq, summary, source)
			VALUES ($1, $2, $3, $4, $5, 'dreaming')
			ON CONFLICT (conversation_id, run_id) DO UPDATE SET summary = EXCLUDED.summary, source = EXCLUDED.source`,
			id, entry.RunID, entry.UserSeq, entry.FinalSeq, entry.Text); err != nil {
			return err
		}
	}
	return nil
}
