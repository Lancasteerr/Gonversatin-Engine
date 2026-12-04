package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"gonversatin/internal/workingcontext"
)

func (j *journal) loadSummary(ctx context.Context) (workingcontext.SummaryState, error) {
	var state workingcontext.SummaryState
	err := j.conn.QueryRow(ctx, `
		SELECT summary, compacted_until_seq, summary_tokens, version
		FROM context_states WHERE conversation_id = $1`, j.conversationID).
		Scan(&state.Text, &state.CompactedUntilSeq, &state.Tokens, &state.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return workingcontext.SummaryState{}, nil
	}
	return state, err
}

// SaveSummary 在同一条语句内更新摘要和游标，旧版本的写入不能覆盖新状态。
func (j *journal) SaveSummary(ctx context.Context, state workingcontext.SummaryState) error {
	var tag pgconn.CommandTag
	var err error
	if state.Version == 1 {
		tag, err = j.conn.Exec(ctx, `
			INSERT INTO context_states (conversation_id, summary, compacted_until_seq, summary_tokens, version)
			VALUES ($1, $2, $3, $4, $5) ON CONFLICT (conversation_id) DO NOTHING`,
			j.conversationID, state.Text, state.CompactedUntilSeq, state.Tokens, state.Version)
	} else {
		tag, err = j.conn.Exec(ctx, `
			UPDATE context_states SET summary = $2, compacted_until_seq = $3, summary_tokens = $4,
				version = $5, updated_at = now()
			WHERE conversation_id = $1 AND version = $5 - 1 AND compacted_until_seq < $3`,
			j.conversationID, state.Text, state.CompactedUntilSeq, state.Tokens, state.Version)
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("摘要游标或版本已变化")
	}
	return nil
}
