package web

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"gonversatin/internal/conversation"
)

// 缺少当前会话时不能退回普通聊天的新建逻辑，重置也必须明确指定目标。
func TestDollInvalidRequest(t *testing.T) {
	h := testServer(t)
	for path, body := range map[string]string{
		"/api/doll/1/chat":     `{"text":"你好"}`,
		"/api/doll/0/chat":     `{"conversation_id":"1","text":"你好"}`,
		"/api/doll/1/reset":    `{}`,
		"/api/doll/2/reset":    `{"conversation_id":1}`,
		"/api/doll/3/reset":    `{"conversation_id":"01"}`,
		"/api/doll/4/reset":    `{"conversation_id":"1","text":"重置"}`,
		"/api/doll/1/messages": "",
		"/api/doll/1/messages?conversation_id=1&conversation_id=2": "",
	} {
		r := httptest.NewRequest("GET", "http://localhost"+path, nil)
		if body != "" {
			r = httptest.NewRequest("POST", "http://localhost"+path, strings.NewReader(body))
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 400 {
			t.Fatal(path, w.Code, w.Body.String())
		}
	}
}

// 真实数据库和模拟模型共同验证旧标签页、普通 API、上下文与分页的隔离。
func TestDollLifecycle(t *testing.T) {
	app := integrationApp(t, func(_ context.Context, req conversation.ModelRequest) (conversation.Message, error) {
		last := req.Messages[len(req.Messages)-1].Text
		var previous bool
		for _, m := range req.Messages[:len(req.Messages)-1] {
			previous = previous || m.Text == "第一轮"
		}
		if (last == "第二轮") != previous {
			t.Errorf("上下文与预期不符，输入 %q，包含首轮 %v", last, previous)
		}
		return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Reply":"完成","Memories":[]}`}, nil
	})
	if err := app.Store.EnsureDoll(t.Context()); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(New(t.Context(), app))
	defer server.Close()
	api := server.URL + "/api"
	d := requestJSON[dollReply](t, api+"/doll", "", 200)
	base := fmt.Sprintf("%s/doll/%d", api, d.ID)
	history := fmt.Sprintf("%s/messages?conversation_id=%d", base, d.ConversationID)
	ordinary := fmt.Sprintf("%s/conversations/%d/messages", api, d.ConversationID)
	prompt := func(id int64, text string) string {
		return fmt.Sprintf(`{"conversation_id":"%d","text":%q}`, id, text)
	}
	for _, text := range []string{"第一轮", "第二轮"} {
		v := requestJSON[chatReply](t, base+"/chat", prompt(d.ConversationID, text), 200)
		if v.ConversationID != d.ConversationID || v.Reply != "完成" {
			t.Fatal(v)
		}
	}
	p := requestJSON[page[turn]](t, history+"&limit=1", "", 200)
	if len(p.Items) != 1 || p.Items[0].User != "第二轮" || p.Next == "" {
		t.Fatal(p)
	}
	older := history + "&cursor=" + p.Next
	if page := requestJSON[page[turn]](t, older, "", 200); len(page.Items) != 1 || page.Items[0].User != "第一轮" {
		t.Fatal(page)
	}
	stale := prompt(d.ConversationID, "继续")
	reset := fmt.Sprintf(`{"conversation_id":"%d"}`, d.ConversationID)
	requestJSON[any](t, ordinary, "", 404)
	requestJSON[any](t, api+"/chat", stale, 404)
	requestJSON[any](t, fmt.Sprintf("%s/doll/%d/reset", api, d.ID+1), reset, 404)
	next := requestJSON[dollReply](t, base+"/reset", reset, 200)
	if next.ID != d.ID || next.ConversationID == d.ConversationID || next != requestJSON[dollReply](t, api+"/doll", "", 200) {
		t.Fatal(next)
	}
	requestJSON[any](t, older, "", 409)
	requestJSON[any](t, base+"/chat", stale, 409)
	requestJSON[any](t, base+"/reset", reset, 409)
	requestJSON[any](t, ordinary, "", 404)
	requestJSON[any](t, api+"/chat", stale, 404)
	fresh := fmt.Sprintf("%s/messages?conversation_id=%d", base, next.ConversationID)
	if p := requestJSON[page[turn]](t, fresh, "", 200); len(p.Items) != 0 {
		t.Fatal(p)
	}
	requestJSON[chatReply](t, base+"/chat", prompt(next.ConversationID, "重置后"), 200)
	if list := requestJSON[page[conversationItem]](t, api+"/conversations", "", 200); len(list.Items) != 0 {
		t.Fatal(list)
	}
}
