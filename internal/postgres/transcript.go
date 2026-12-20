package postgres

import (
	"context"
	"encoding/json"
	"time"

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

// Transcript 独立读取历史，不申请执行锁。先按提问定位整轮，再在同一个查询快照内读取全部事件。
// 轮次从新到旧返回，每轮内部按消息原序排列，避免跨页拆开工具调用与回执。
func (s *Store) Transcript(ctx context.Context, id, before int64, limit int) ([]TranscriptTurn, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer closeConnection(ctx, conn)
	rows, err := conn.Query(ctx, `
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 只有空页需要区分会话不存在和已翻到底。
	if len(turns) == 0 {
		var exists bool
		if err := conn.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM conversations WHERE id=$1)", id).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrConversationMissing
		}
	}
	return turns, nil
}
