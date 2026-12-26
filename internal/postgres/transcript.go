package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"

	"gonversatin/internal/conversation"
)

// TranscriptTurn 是页面回看的一轮原文。未提交最终回复时 Reply 为 nil。
type TranscriptTurn struct {
	Seq        int64
	CreatedAt  time.Time
	User       string
	Reply      *string
	ToolEvents []conversation.Message
}

// Transcript 仅允许回看普通对话。
func (s *Store) Transcript(ctx context.Context, id, before int64, limit int) ([]TranscriptTurn, error) {
	return s.transcript(ctx, Doll{ConversationID: id}, before, limit)
}

// DollTranscript 每页都要核对当前会话，重置后旧页的游标不能继续翻页。
func (s *Store) DollTranscript(ctx context.Context, expected Doll, before int64, limit int) ([]TranscriptTurn, error) {
	if expected.ID <= 0 {
		return nil, ErrConversationMissing
	}
	return s.transcript(ctx, expected, before, limit)
}

// 归属检查与消息读取共享只读快照，不阻塞正在执行的聊天。
func (s *Store) transcript(ctx context.Context, target Doll, before int64, limit int) ([]TranscriptTurn, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer closeConnection(ctx, conn)
	var turns []TranscriptTurn
	opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err = pgx.BeginTxFunc(ctx, conn, opts, func(tx pgx.Tx) error {
		if target.ID == 0 {
			if err := tx.QueryRow(ctx, ordinaryConversation, target.ConversationID).Scan(&target.ConversationID); err != nil {
				return conversationError(err)
			}
		} else {
			d, err := scanDoll(tx.QueryRow(ctx, selectDoll))
			if err != nil {
				return err
			}
			if err := d.Check(target); err != nil {
				return err
			}
		}
		var err error
		turns, err = readTranscript(ctx, tx, target.ConversationID, before, limit)
		return err
	})
	return turns, err
}

// 轮次从新到旧返回，每轮内部按消息原序排列，避免跨页拆开工具调用与回执。
func readTranscript(ctx context.Context, tx pgx.Tx, id, before int64, limit int) ([]TranscriptTurn, error) {
	rows, err := tx.Query(ctx, `
  WITH inputs AS (
    SELECT seq, created_at, run_id FROM messages
    WHERE conversation_id=$1 AND kind='user' AND ($2::bigint=0 OR seq<$2)
    ORDER BY seq DESC LIMIT $3
  )
  SELECT u.seq,u.created_at,m.seq,m.kind,m.content
  FROM inputs u JOIN messages m ON m.conversation_id=$1 AND m.run_id=u.run_id
  ORDER BY u.seq DESC,m.seq`, id, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var turns []TranscriptTurn
	for rows.Next() {
		var seq int64
		var at time.Time
		var msg conversation.Message
		var kind string
		var body []byte
		if err := rows.Scan(&seq, &at, &msg.Seq, &kind, &body); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(body, &msg); err != nil {
			return nil, err
		}
		if len(turns) == 0 || turns[len(turns)-1].Seq != seq {
			turns = append(turns, TranscriptTurn{Seq: seq, CreatedAt: at.UTC()})
		}
		t := &turns[len(turns)-1]
		msg.Kind = conversation.Kind(kind)
		switch msg.Kind {
		case conversation.User:
			t.User = msg.Text
		case conversation.AssistantFinal:
			t.Reply = &msg.Text
		case conversation.AssistantToolCalls, conversation.ToolReceipt:
			t.ToolEvents = append(t.ToolEvents, msg)
		}
	}
	return turns, rows.Err()
}
