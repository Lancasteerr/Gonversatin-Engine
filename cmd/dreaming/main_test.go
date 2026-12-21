package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"gonversatin/internal/testdb"
)

// 已取消的根上下文允许验证入口装配和任务选择，无需访问服务。
func TestResidentCLI(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("QWEN_BASE_URL", "http://127.0.0.1:1")
	t.Setenv("DASHSCOPE_API_KEY", "fixture")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, job := range []string{"all", "snapshot", "short-term"} {
		var logs bytes.Buffer
		if err := run(ctx, []string{"--once=false", "--job", job}, &logs, &logs); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"snapshot", "short-term"} {
			if strings.Contains(logs.String(), name) != (job == "all" || job == name) {
				t.Fatal(job, logs.String())
			}
		}
	}
	for _, args := range [][]string{{"--job", "all"}, {"--job", "snapshot", "--conversation", "1"},
		{"--once=false", "--job", "all", "--conversation", "2"}, {"--limit", "0"}, {"--batch", "-1"}} {
		var out bytes.Buffer
		if err := run(ctx, args, &out, &out); err == nil {
			t.Fatalf("应拒绝参数 %v", args)
		}
	}
}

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
