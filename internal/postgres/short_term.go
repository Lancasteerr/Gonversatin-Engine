package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"gonversatin/internal/shortterm"
)

func (j *journal) ReadShortTerm(ctx context.Context, ids []string) ([]shortterm.Entry, error) {
	rows, err := j.conn.Query(ctx, `
		SELECT run_id, user_seq, final_seq, summary FROM short_term_entries
		WHERE conversation_id = $1 AND run_id = ANY($2::text[]) ORDER BY final_seq`, j.conversationID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []shortterm.Entry
	for rows.Next() {
		var entry shortterm.Entry
		if err := rows.Scan(&entry.RunID, &entry.UserSeq, &entry.FinalSeq, &entry.Text); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

// SaveProvisional 只补缺行。Dreaming 已发布的行即使与前台竞争也会保留。
func (j *journal) SaveProvisional(ctx context.Context, window int, entries []shortterm.Entry) error {
	return pgx.BeginFunc(ctx, j.conn, func(tx pgx.Tx) error {
		first, err := windowStart(ctx, tx, j.conversationID, window)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM short_term_entries
			WHERE conversation_id = $1 AND final_seq < $2 AND source = 'provisional'`, j.conversationID, first); err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.FinalSeq < first {
				continue
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO short_term_entries (conversation_id, run_id, user_seq, final_seq, summary, source)
				VALUES ($1, $2, $3, $4, $5, 'provisional')
				ON CONFLICT (conversation_id, run_id) DO NOTHING`, j.conversationID, entry.RunID, entry.UserSeq, entry.FinalSeq, entry.Text); err != nil {
				return err
			}
		}
		return nil
	})
}
