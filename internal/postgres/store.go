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

// ResolveConversation 返回新建会话或已存在的指定会话 ID。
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
	if err := conn.QueryRow(ctx, `SELECT id FROM conversations WHERE id = $1`, id).Scan(&id); err != nil {
		return 0, conversationError(err)
	}
	return id, nil
}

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
	// 锁定后读取真实末尾序号，包含已经压缩及中断 Run 的原始记录。
	var lastSeq int64
	err = conn.QueryRow(ctx, `
		SELECT COALESCE((SELECT max(seq) FROM messages WHERE conversation_id = $1), 0)
		FROM conversations WHERE id = $1`, id).Scan(&lastSeq)
	if err != nil {
		return conversationError(err)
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
