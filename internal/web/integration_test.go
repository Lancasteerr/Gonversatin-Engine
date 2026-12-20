package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gonversatin/internal/chat"
	"gonversatin/internal/conversation"
	"gonversatin/internal/testdb"
)

type testModel func(context.Context, conversation.ModelRequest) (conversation.Message, error)

func (m testModel) Complete(ctx context.Context, req conversation.ModelRequest) (conversation.Message, error) {
	return m(ctx, req)
}

// 模型输入输出由测试控制，消息写入、会话锁和工具执行均走真实路径。
func integrationApp(t *testing.T, model testModel) *chat.App {
	t.Helper()
	dsn, _ := testdb.Open(t, "", "")
	env := map[string]string{"DATABASE_URL": dsn, "QWEN_BASE_URL": "http://localhost/v1", "DASHSCOPE_API_KEY": "fixture"}
	app, err := chat.New(filepath.Join(t.TempDir(), ".env"), func(k string) (string, bool) { v, ok := env[k]; return v, ok })
	if err != nil {
		t.Fatal(err)
	}
	app.Agent.Model = model
	app.Agent.RunTimeout = 10 * time.Second
	return app
}

// 发起独立 HTTP 请求，避免复用刚刚取消的请求上下文。
func requestJSON[T any](t *testing.T, url, body string, status int) T {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	method := "GET"
	if body != "" {
		method = "POST"
	}
	req, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var v T
	if err := json.NewDecoder(res.Body).Decode(&v); err != nil || res.StatusCode != status {
		t.Fatal(res.Status, err, v)
	}
	return v
}

// 先确认客户端与服务端都已观察到断线，再放行模型。全程不依赖固定休眠时间。
func TestWebDisconnect(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	app := integrationApp(t, func(ctx context.Context, _ conversation.ModelRequest) (conversation.Message, error) {
		if calls.Add(1) == 1 {
			close(started)
			select {
			case <-release:
			case <-ctx.Done():
				return conversation.Message{}, ctx.Err()
			}
		}
		return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Reply":"完成","Memories":["未发布"]}`}, nil
	})
	service, stop := context.WithCancel(t.Context())
	handler := New(service, app)
	disconnected, finished := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test-Disconnect") != "" {
			context.AfterFunc(r.Context(), func() { close(disconnected) })
			defer close(finished)
		}
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	defer stop()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", server.URL+"/api/chat", strings.NewReader(`{"text":"第一条"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-Disconnect", "yes")
	done := make(chan error, 1)
	go func() {
		res, err := http.DefaultClient.Do(req)
		if res != nil {
			res.Body.Close()
		}
		done <- err
	}()
	wait := func(ch <-chan struct{}) {
		t.Helper()
		select {
		case <-ch:
		case <-time.After(5 * time.Second):
			t.Fatal("等待断线测试事件超时")
		}
	}
	wait(started)
	cancel()
	if err := <-done; err == nil {
		t.Fatal("客户端应已断开")
	}
	wait(disconnected)
	base := server.URL + "/api/conversations"
	list := requestJSON[page[conversationItem]](t, base, "", 200)
	if len(list.Items) != 1 {
		t.Fatal(list)
	}
	id := list.Items[0].ID
	history := fmt.Sprintf("%s/%d/messages", base, id)
	next := fmt.Sprintf(`{"conversation_id":"%d","text":"继续"}`, id)
	before := requestJSON[page[turn]](t, history, "", 200)
	if len(before.Items) != 1 || before.Items[0].Reply != nil {
		t.Fatal(before)
	}
	requestJSON[any](t, server.URL+"/api/chat", next, 409)
	close(release)
	wait(finished)
	after := requestJSON[page[turn]](t, history, "", 200)
	if len(after.Items) != 1 || after.Items[0].Reply == nil || *after.Items[0].Reply != "完成" || calls.Load() != 1 {
		t.Fatal(after)
	}
	if data := requestJSON[[]any](t, server.URL+"/api/memory/snapshot", "", 200); len(data) != 0 {
		t.Fatal(data)
	}
	requestJSON[chatReply](t, server.URL+"/api/chat", next, 200)
}

// 首轮超时后立即续聊，确认执行权已经释放，且工具历史能按轮返回。
func TestWebTimeoutAndTools(t *testing.T) {
	var calls atomic.Int32
	app := integrationApp(t, func(ctx context.Context, _ conversation.ModelRequest) (conversation.Message, error) {
		switch calls.Add(1) {
		case 1:
			<-ctx.Done()
			return conversation.Message{}, ctx.Err()
		case 2:
			return conversation.Message{Kind: conversation.AssistantToolCalls, ToolCalls: []conversation.ToolCall{{ID: "x", Name: "multiply", Arguments: `{"a":17,"b":23}`}}}, nil
		default:
			return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Reply":"391","Memories":[]}`}, nil
		}
	})
	short := *app
	short.Agent.RunTimeout = time.Second
	first := httptest.NewServer(New(t.Context(), &short))
	defer first.Close()
	failed := requestJSON[chatReply](t, first.URL+"/api/chat", `{"text":"超时"}`, 504)
	if failed.ConversationID == 0 || calls.Load() != 1 {
		t.Fatal(failed)
	}
	server := httptest.NewServer(New(t.Context(), app))
	defer server.Close()
	next := fmt.Sprintf(`{"conversation_id":"%d","text":"17乘23"}`, failed.ConversationID)
	result := requestJSON[chatReply](t, server.URL+"/api/chat", next, 200)
	if result.Reply != "391" {
		t.Fatal(result)
	}
	path := fmt.Sprintf("%s/api/conversations/%d/messages", server.URL, result.ConversationID)
	p := requestJSON[page[turn]](t, path, "", 200)
	if len(p.Items) != 2 || p.Items[0].Reply != nil || len(p.Items[1].Tools) != 1 || p.Items[1].Tools[0] != (toolStatus{"multiply", conversation.Succeeded}) {
		t.Fatal(p)
	}
}
