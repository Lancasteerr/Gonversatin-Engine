package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gonversatin/internal/chat"
	"gonversatin/internal/dreaming"
	"gonversatin/internal/testdb"
)

// 使用本地模型端点和独立数据库，同时覆盖真实 Qwen 协议、HTTP 路由和两项自动发布。
func TestWebDreaming(t *testing.T) {
	dsn, db := testdb.Open(t, "", "")
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	started, release := make(chan struct{}), make(chan struct{})
	var attempts atomic.Int32
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Messages []struct{ Content string } }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Messages) < 2 {
			t.Errorf("模型请求不完整: %v", err)
			w.WriteHeader(400)
			return
		}
		reply := `{"Reply":"收到","Memories":[]}`
		switch {
		case strings.Contains(body.Messages[0].Content, "逐轮短期概要"):
			var turns []map[string]string
			if err := json.Unmarshal([]byte(body.Messages[1].Content), &turns); err != nil {
				t.Error(err)
				return
			}
			// 摘要项只返回轮次标识和概要，不将原文回传给解码器。
			items := make([]map[string]string, 0, len(turns))
			for _, turn := range turns {
				items = append(items, map[string]string{"run_id": turn["run_id"], "summary": "正式概要"})
			}
			data, _ := json.Marshal(map[string]any{"Summaries": items})
			reply = string(data)
		case strings.Contains(body.Messages[0].Content, "跨会话的用户快照"):
			switch attempts.Add(1) {
			case 1:
				// 首次整理失败，下一轮仍应读取同一条记忆。
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			case 2:
				close(started)
				select {
				case <-release:
				case <-ctx.Done():
					return
				}
				fmt.Fprintf(w, `{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","tool_calls":[{"id":"a","type":"function","function":{"name":"create_node","arguments":%q}}]}}]}`,
					`{"title":"语言","content":"使用 Go","memory_ids":[1]}`)
				return
			}
			reply = `{"Completed":true}`
		case body.Messages[len(body.Messages)-1].Content == "使用 Go":
			reply = `{"Reply":"收到","Memories":["使用 Go"]}`
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"role":"assistant","content":%q},"finish_reason":"stop"}]}`, reply)
	}))
	defer model.Close()
	defer cancel()
	t.Setenv("DATABASE_URL", dsn)
	t.Setenv("QWEN_BASE_URL", model.URL)
	t.Setenv("DASHSCOPE_API_KEY", "fixture")
	app, err := chat.New(".env", os.LookupEnv)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, listener, app, dreaming.Schedule{ShortTerm: 50 * time.Millisecond, Snapshot: 50 * time.Millisecond})
	}()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	chatOnce := func(text string) {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+addr+"/api/chat",
			strings.NewReader(fmt.Sprintf(`{"text":%q}`, text)))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatal(res.Status)
		}
	}
	chatOnce("使用 Go")
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("未自动重试快照任务")
	}
	// 快照推理尚未返回时，共享客户端必须仍可响应前台对话。
	chatOnce("继续")
	close(release)
	for {
		var ready bool
		err := db.QueryRow(ctx, `SELECT through_memory_id=1 AND nodes->0->>'title'='语言'
            AND (SELECT count(*) FROM short_term_entries WHERE source='dreaming')=2
            FROM user_snapshot WHERE singleton`).Scan(&ready)
		if err != nil {
			t.Fatal(err)
		}
		if ready {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if attempts.Load() != 3 {
		t.Fatalf("意外的快照调用次数 %d", attempts.Load())
	}
}

// 端口冲突时应直接返回监听错误，不进入调度循环。
func TestWebPortInUse(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("QWEN_BASE_URL", "http://127.0.0.1:1")
	t.Setenv("DASHSCOPE_API_KEY", "fixture")
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	var listenErr *net.OpError
	if err := run(ctx, listener.Addr().String()); !errors.As(err, &listenErr) || listenErr.Op != "listen" {
		t.Fatalf("应报告端口冲突: %v", err)
	}
}

// 模拟重启时已有积压。监听意外中断必须取消正在等待模型的请求并返回原错误。
func TestListenerFailureStopsDreaming(t *testing.T) {
	dsn, db := testdb.Open(t, "", "")
	if _, err := db.Exec(t.Context(), `INSERT INTO conversations DEFAULT VALUES;
		INSERT INTO messages(conversation_id,seq,run_id,kind,content)
		VALUES (1,1,'old','user','{"text":"用户"}'),(1,2,'old','assistant_final','{"text":"回复"}')`); err != nil {
		t.Fatal(err)
	}
	started, canceled := make(chan struct{}), make(chan struct{})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		close(started)
		select {
		case <-r.Context().Done():
			close(canceled)
		case <-ctx.Done():
		}
	}))
	defer model.Close()
	defer cancel()
	t.Setenv("DATABASE_URL", dsn)
	t.Setenv("QWEN_BASE_URL", model.URL)
	t.Setenv("DASHSCOPE_API_KEY", "fixture")
	app, err := chat.New(".env", os.LookupEnv)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, listener, app, dreaming.Schedule{ShortTerm: time.Hour, Snapshot: time.Hour})
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("未立即处理历史积压")
	}
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, net.ErrClosed) {
		t.Fatalf("未返回监听错误: %v", err)
	}
	select {
	case <-canceled:
	case <-ctx.Done():
		t.Fatal("模型请求未随 Web 停止")
	}
}
