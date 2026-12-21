package main

import (
	"bytes"
	"strings"
	"testing"

	"gonversatin/internal/testdb"
)

// 单次执行使用独立空库。任何意外推理都会因本地无效端点而失败。
func TestOnce(t *testing.T) {
	dsn, db := testdb.Open(t, "", "")
	t.Setenv("DATABASE_URL", dsn)
	t.Setenv("QWEN_BASE_URL", "http://127.0.0.1:1")
	t.Setenv("DASHSCOPE_API_KEY", "fixture")
	t.Setenv("DREAMING_SHORT_TERM_INTERVAL", "invalid")
	t.Setenv("CONTEXT_TIMEZONE", "invalid")
	if _, err := db.Exec(t.Context(), "INSERT INTO conversations DEFAULT VALUES"); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	for _, args := range [][]string{nil, {"--job", "short-term", "--conversation", "1", "--batch", "2", "--limit", "1"}} {
		if err := run(t.Context(), args, &out, &out); err != nil {
			t.Fatal(err)
		}
	}
	if err := run(t.Context(), []string{"--conversation", "2"}, &out, &out); err == nil || !strings.Contains(err.Error(), "会话不存在") {
		t.Fatalf("指定会话应先校验存在性: %v", err)
	}
	t.Setenv("CONTEXT_TIMEZONE", "UTC")
	if err := run(t.Context(), []string{"--job", "snapshot"}, &out, &out); err != nil || out.Len() != 0 {
		t.Fatalf("空批次应静默退出: %v %s", err, out.String())
	}
}
