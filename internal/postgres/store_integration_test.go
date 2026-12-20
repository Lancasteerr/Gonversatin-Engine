package postgres

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"gonversatin/internal/conversation"
	"gonversatin/internal/workingcontext"
)

// PostgreSQL 集成测试在独立 schema 应用迁移，并在测试结束时只清理自己的 schema。
func integrationStore(t *testing.T) (*Store, *pgx.Conn) {
	t.Helper()
	return migratedStore(t, "", "")
}

// 升级测试在指定迁移前写入旧版数据，其余测试从空库顺序执行全部迁移。
func migratedStore(t *testing.T, before, seedSQL string) (*Store, *pgx.Conn) {
	t.Helper()
	dsn := os.Getenv("GONVERSATIN_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("需要设置 GONVERSATIN_TEST_DATABASE_URL 才运行 PostgreSQL 集成测试")
	}
	store, err := New(dsn)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	admin, err := store.connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	schema := pgx.Identifier{"gonversatin_test_" + strings.ToLower(rand.Text())}.Sanitize()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(ctx, "DROP SCHEMA IF EXISTS "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
		closeConnection(ctx, admin)
	})
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema+"; SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	store.config.RuntimeParams["search_path"] = schema
	paths, err := filepath.Glob("../../migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("没有找到数据库迁移")
	}
	for _, path := range paths {
		if filepath.Base(path) == before {
			if _, err := admin.Exec(ctx, seedSQL); err != nil {
				t.Fatalf("在 %s 前写入旧版数据: %v", before, err)
			}
		}
		migration, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, string(migration)); err != nil {
			t.Fatalf("应用 %s: %v", path, err)
		}
	}
	return store, admin
}

func TestPostgresRunRecovery(t *testing.T) {
	store, admin := integrationStore(t)
	ctx := t.Context()
	id, err := store.ResolveConversation(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	manager := workingcontext.Manager{Store: store, SystemPrompt: "测试", Budget: workingcontext.DefaultBudget()}
	crash := errors.New("模拟工具批次中断")
	err = manager.WithRun(ctx, id, func(w *workingcontext.WorkingContext) error {
		err := store.WithRun(ctx, id, func(workingcontext.Journal) error {
			return errors.New("同会话的第二个 Run 不应进入")
		})
		if !errors.Is(err, ErrConversationBusy) {
			t.Fatalf("会话互斥失效: %v", err)
		}
		if _, err := w.Append(ctx, conversation.Message{Kind: conversation.User, Text: "上一轮"}); err != nil {
			return err
		}
		seq, err := w.Append(ctx, conversation.Message{Kind: conversation.AssistantToolCalls, Text: "先调用工具", ToolCalls: []conversation.ToolCall{
			{ID: "a", Pending: true}, {ID: "b", Pending: true}, {ID: "c", Pending: true},
		}})
		if err != nil {
			return err
		}
		for _, receipt := range []conversation.Receipt{
			{AssistantSeq: seq, CallID: "a", Source: conversation.FromTool, Status: conversation.Succeeded, Content: "真实结果"},
			{AssistantSeq: seq, CallID: "b", Source: conversation.FromRuntime, Status: conversation.Unconfirmed, Content: "等待超时"},
		} {
			if _, err := w.Append(ctx, conversation.Message{Kind: conversation.ToolReceipt, Receipt: &receipt}); err != nil {
				return err
			}
		}
		return crash
	})
	if !errors.Is(err, crash) {
		t.Fatalf("上一轮应中断: %v", err)
	}
	// 新的存储实例和专用连接模拟下一次 CLI 进程。
	manager.Store = &Store{config: store.config.Copy()}
	err = manager.WithRun(ctx, id, func(w *workingcontext.WorkingContext) error {
		if _, err := w.Append(ctx, conversation.Message{Kind: conversation.User, Text: "新一轮"}); err != nil {
			return err
		}
		request, err := w.Prepare(ctx, nil)
		if err != nil {
			return err
		}
		messages := request.Messages
		// 恢复区仅含中断工具批次，未完成的用户输入不进入完整历史。
		if len(messages) != 6 || messages[1].Text != "先调用工具" || !messages[1].ToolCalls[2].Pending || messages[5].Text != "新一轮" {
			t.Fatalf("历史与新消息顺序不正确: %+v", messages)
		}
		want := []conversation.ReceiptSource{conversation.FromTool, conversation.FromRuntime, conversation.FromRecovery}
		for i, source := range want {
			receipt := messages[2+i].Receipt
			if receipt == nil || receipt.Source != source || receipt.CallID != []string{"a", "b", "c"}[i] {
				t.Fatalf("回执 %d 配对失败: %+v", i, receipt)
			}
		}
		if messages[4].Seq != 0 || messages[4].Receipt.Status != conversation.Unconfirmed || messages[5].Seq != 5 {
			t.Fatal("恢复说明不能占据真实消息序号")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var count int
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM messages WHERE conversation_id = $1`, id).Scan(&count); err != nil || count != 5 {
		t.Fatalf("只应保存五条原始消息: %d, %v", count, err)
	}
}
