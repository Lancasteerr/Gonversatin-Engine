package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// Doll 的身份稳定，重置只替换当前会话。
type Doll struct {
	ID             int64
	ConversationID int64
}

// Check 校验客户端看到的绑定，避免重置前的请求误入新会话。
func (d Doll) Check(expected Doll) error {
	if d.ID != expected.ID {
		return ErrConversationMissing
	}
	if d.ConversationID != expected.ConversationID {
		return ErrDollReset
	}
	return nil
}

// EnsureDoll 仅在 Web 启动时调用。串行化首次创建，避免多个进程留下多余会话。
func (s *Store) EnsureDoll(ctx context.Context) error {
	conn, err := s.connect(ctx)
	if err != nil {
		return err
	}
	defer closeConnection(ctx, conn)
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "LOCK TABLE dolls IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return err
		}
		var id int64
		err := tx.QueryRow(ctx, `INSERT INTO conversations (doll_id)
			SELECT NULL::bigint WHERE NOT EXISTS (SELECT FROM dolls) RETURNING id`).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		// 绑定在同一事务中完成，普通列表不会看到未归属的会话。
		_, err = tx.Exec(ctx, `WITH created AS (
			INSERT INTO dolls (conversation_id) VALUES ($1) RETURNING id
		) UPDATE conversations SET doll_id = created.id FROM created WHERE conversations.id = $1`, id)
		return err
	})
}

// GetDoll 只读取单用户库的当前绑定，不在读取时隐式新建。
func (s *Store) GetDoll(ctx context.Context) (Doll, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return Doll{}, err
	}
	defer closeConnection(ctx, conn)
	return scanDoll(conn.QueryRow(ctx, selectDoll))
}

const selectDoll = "SELECT id, conversation_id FROM dolls"

func scanDoll(row pgx.Row) (Doll, error) {
	var d Doll
	err := row.Scan(&d.ID, &d.ConversationID)
	if err != nil {
		return Doll{}, conversationError(err)
	}
	return d, nil
}

// ResetDoll 用客户端看到的会话作为前提。锁住绑定后复核，重复提交不会连续重置。
func (s *Store) ResetDoll(ctx context.Context, expected Doll) (Doll, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return Doll{}, err
	}
	defer closeConnection(ctx, conn)
	var next Doll
	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		current, err := scanDoll(tx.QueryRow(ctx, selectDoll+" FOR UPDATE"))
		if err != nil {
			return err
		}
		if err := current.Check(expected); err != nil {
			return err
		}
		// 与 WithRun 使用同一把锁。正在推理时直接返回，提交或回滚自动释放。
		var locked bool
		if err := tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock($1::bigint)", current.ConversationID).Scan(&locked); err != nil {
			return err
		}
		if !locked {
			return ErrConversationBusy
		}
		// 旧记录保留原有归属，仅新会话可以通过 Doll 入口访问。
		next, err = scanDoll(tx.QueryRow(ctx, `WITH fresh AS (
			INSERT INTO conversations (doll_id) VALUES ($1) RETURNING id
		) UPDATE dolls d SET conversation_id = fresh.id FROM fresh WHERE d.id = $1
		RETURNING d.id, d.conversation_id`, current.ID))
		return err
	})
	if err != nil {
		return Doll{}, err
	}
	return next, nil
}
