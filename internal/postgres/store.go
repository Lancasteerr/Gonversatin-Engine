package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"gonversatin/internal/workingcontext"
)

var (
	ErrConversationBusy    = errors.New("会话正在执行")
	ErrConversationMissing = errors.New("会话不存在")
	ErrDollReset           = errors.New("Doll 会话已重置")
)

// Store 每轮使用一条专用 PostgreSQL 连接，锁与读写的生命周期一致。
type Store struct {
	config *pgx.ConnConfig
}

func New(dsn string) (*Store, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("需要配置 DATABASE_URL")
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		// 驱动的解析错误可能包含原始 DSN，不将凭据带入 CLI 错误。
		return nil, errors.New("DATABASE_URL 不是有效的 PostgreSQL 连接配置")
	}
	return &Store{config: config}, nil
}

// ResolveConversation 供普通聊天和 CLI 使用，不能通过会话 ID 进入 Doll。
func (s *Store) ResolveConversation(ctx context.Context, id int64) (int64, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return 0, err
	}
	defer closeConnection(ctx, conn)
	if id == 0 {
		if err := conn.QueryRow(ctx, `INSERT INTO conversations DEFAULT VALUES RETURNING id`).Scan(&id); err != nil {
			return 0, fmt.Errorf("创建会话: %w", err)
		}
		return id, nil
	}
	if err := conn.QueryRow(ctx, ordinaryConversation, id).Scan(&id); err != nil {
		return 0, conversationError(err)
	}
	return id, nil
}

const ordinaryConversation = `SELECT id FROM conversations WHERE id = $1 AND doll_id IS NULL`

// 普通会话与 Doll 当前指向的会话可以执行聊天和短期整理。
const activeConversation = `(c.doll_id IS NULL OR EXISTS (SELECT FROM dolls WHERE conversation_id = c.id))`

func (s *Store) WithRun(ctx context.Context, id int64, run func(workingcontext.Journal) error) error {
	conn, err := s.connect(ctx)
	if err != nil {
		return err
	}
	defer closeConnection(ctx, conn)
	var locked bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1::bigint)`, id).Scan(&locked); err != nil {
		return fmt.Errorf("获取会话执行权: %w", err)
	}
	if !locked {
		return ErrConversationBusy
	}
	// 解析后可能发生重置。取得执行锁后再确认归属，拒绝向旧会话追加消息。
	var lastSeq int64
	var active bool
	err = conn.QueryRow(ctx, `
		SELECT COALESCE((SELECT max(seq) FROM messages WHERE conversation_id = $1), 0),
		       `+activeConversation+`
		FROM conversations c WHERE c.id = $1`, id).Scan(&lastSeq, &active)
	if err != nil {
		return conversationError(err)
	}
	if !active {
		return ErrDollReset
	}
	return run(&journal{conn: conn, conversationID: id, startSeq: lastSeq + 1, nextSeq: lastSeq + 1})
}

func (s *Store) connect(ctx context.Context) (*pgx.Conn, error) {
	conn, err := pgx.ConnectConfig(ctx, s.config.Copy())
	if err != nil {
		return nil, fmt.Errorf("连接 PostgreSQL: %w", err)
	}
	return conn, nil
}

func closeConnection(ctx context.Context, conn *pgx.Conn) {
	// 专用连接不回池，关闭 PostgreSQL 会话即可释放全部会话锁。
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	_ = conn.Close(cleanup)
}

func conversationError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrConversationMissing
	}
	return fmt.Errorf("读取会话: %w", err)
}
