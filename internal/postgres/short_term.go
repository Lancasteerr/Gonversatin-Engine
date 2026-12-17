package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"gonversatin/internal/shortterm"
)

// SaveProvisional 只补缺行。Dreaming 已发布的行即使与前台竞争也会保留。
func (j *journal) SaveProvisional(ctx context.Context, entries []shortterm.Entry) error {
	// 临时写入单独用连接，超时不能使前台原始消息连接失效。
	conn, err := pgx.ConnectConfig(ctx, j.conn.Config())
	if err != nil {
		return err
	}
	defer closeConnection(ctx, conn)
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		for _, entry := range entries {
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
