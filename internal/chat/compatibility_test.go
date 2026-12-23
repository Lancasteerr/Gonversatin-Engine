package chat

import (
	"context"
	"os"
	"testing"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/testdb"
	"gonversatin/internal/workingcontext"
)

// TestQwenCompatibility 会产生真实模型费用，只在显式开启时使用隔离测试库和合成数据。
// 每条链路单独判断，避免聊天失败掩盖摘要或快照的兼容性问题。
func TestQwenCompatibility(t *testing.T) {
	if os.Getenv("GONVERSATIN_TEST_QWEN") != "1" {
		t.Skip("仅在显式开启线上兼容性测试时调用 Qwen")
	}
	if os.Getenv("GONVERSATIN_TEST_DATABASE_URL") == "" {
		t.Fatal("线上兼容性测试需要独立的 GONVERSATIN_TEST_DATABASE_URL")
	}
	dsn, db := testdb.Open(t, "", "")
	t.Setenv("DATABASE_URL", dsn)
	app, err := New("../../.env", os.LookupEnv)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	t.Logf("验证模型 %s", app.ModelName)
	for _, tc := range []struct {
		name, prompt string
		tool         bool
	}{
		{"直接回答", "请简短问候，不需要调用工具。", false},
		{"工具回执", "请务必调用 multiply 计算 173141 乘以 93821，收到工具回执后再回答。", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id, err := app.Store.ResolveConversation(ctx, 0)
			if err != nil {
				t.Fatal(err)
			}
			agent := app.Agent
			agent.CaptureFailed = func() { t.Error("模型未返回合法的 Memories 数组") }
			_, runErr := agent.RunChat(ctx, id, tc.prompt)
			if runErr != nil {
				t.Error(runErr)
			}
			var used bool
			if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM messages WHERE conversation_id=$1 AND kind='tool_receipt')`, id).Scan(&used); err != nil {
				t.Fatal(err)
			}
			if used != tc.tool {
				t.Errorf("实际收到工具回执=%t，预期=%t", used, tc.tool)
			}
		})
	}

	// 单独准备完整交互，确保即使真实聊天失败，两种后台任务仍有输入。
	id, err := app.Store.ResolveConversation(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = app.Agent.Context.WithRun(ctx, id, func(w *workingcontext.WorkingContext) error {
		if _, err := w.Append(ctx, conversation.Message{Kind: conversation.User, Text: "以后请一直用中文回答。"}); err != nil {
			return err
		}
		return w.Finish(ctx, "好的。", []string{"用户明确偏好所有会话使用中文回答。"})
	})
	if err != nil {
		t.Fatal(err)
	}
	jobs := app.Dreaming()
	jobs.Conversation = id
	t.Run("短期概要", func(t *testing.T) {
		if err := jobs.RunShortTerm(ctx); err != nil {
			t.Fatal(err)
		}
		var count int
		if err := db.QueryRow(ctx, `SELECT count(*) FROM short_term_entries WHERE conversation_id=$1`, id).Scan(&count); err != nil || count != 1 {
			t.Fatalf("预期发布一条概要，得到 %d，错误 %v", count, err)
		}
	})
	t.Run("快照编辑与完成", func(t *testing.T) {
		if err := jobs.RunSnapshot(ctx); err != nil {
			t.Fatal(err)
		}
		tree, err := app.Store.PublishedSnapshot(ctx)
		if err != nil || len(tree) == 0 {
			t.Fatalf("未观察到快照编辑和发布，错误 %v", err)
		}
	})
}
