package chat

import (
	"path/filepath"
	"testing"
	"time"
)

// 两种入口共用同一套限制和时区，不需要访问真实的数据库或模型。
func TestNew(t *testing.T) {
	env := map[string]string{"DATABASE_URL": "postgres://localhost/test", "QWEN_BASE_URL": "https://qwen.example/v1", "DASHSCOPE_API_KEY": "fixture", "CONTEXT_TIMEZONE": "Asia/Shanghai"}
	app, err := New(filepath.Join(t.TempDir(), ".env"), func(k string) (string, bool) { v, ok := env[k]; return v, ok })
	if err != nil {
		t.Fatal(err)
	}
	a := app.Agent
	if app.ModelName != "qwen4-max" || a.Context.Store != app.Store || a.Context.SnapshotLocation.String() != "Asia/Shanghai" ||
		a.Context.SystemPrompt == "" || a.RunTimeout != 2*time.Minute || a.ToolTimeout != 15*time.Second || a.MaxSteps != 8 || len(a.Tools.Definitions()) == 0 {
		t.Fatal("聊天默认配置不完整")
	}
}
