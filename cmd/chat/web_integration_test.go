package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"gonversatin/internal/chat"
	"gonversatin/internal/testdb"
	"gonversatin/internal/web"
)

// CLI 创建会话，Web 使用相同的配置续聊。只替换模型地址，验证真实协议和跨入口历史。
func TestCLIToWeb(t *testing.T) {
	dsn, _ := testdb.Open(t, "", "")
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct{ Content string }
			Format   struct {
				Schema struct {
					Name   string
					Strict bool
				} `json:"json_schema"`
			} `json:"response_format"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		if body.Format.Schema.Name != "chat_final" || !body.Format.Schema.Strict {
			t.Error("CLI 和 Web 均须显式选择严格聊天协议")
		}
		reply := "CLI回复"
		if len(body.Messages) > 0 && body.Messages[len(body.Messages)-1].Content == "继续" {
			reply = "Web回复"
			found := false
			for _, m := range body.Messages {
				if m.Content == "CLI回复" {
					found = true
				}
			}
			if !found {
				t.Error("缺少命令行历史")
			}
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"role":"assistant","content":%q},"finish_reason":"stop"}]}`, `{"Reply":"`+reply+`","Memories":[]}`)
	}))
	defer model.Close()
	// 不读取开发者的 .env，也不访问线上模型。
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", dsn)
	t.Setenv("QWEN_BASE_URL", model.URL)
	t.Setenv("DASHSCOPE_API_KEY", "fixture")
	t.Setenv("CONTEXT_RUNTIME_CONTEXT_ENABLED", "false")
	var out, log bytes.Buffer
	if err := run(t.Context(), []string{"--prompt", "问候"}, &out, &log); err != nil {
		t.Fatal(err)
	}
	var id int64
	if _, err := fmt.Sscanf(log.String(), "会话 ID %d", &id); err != nil || strings.TrimSpace(out.String()) != "CLI回复" {
		t.Fatal(out.String(), log.String())
	}
	app, err := chat.New(".env", os.LookupEnv)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "http://localhost/api/chat", strings.NewReader(fmt.Sprintf(`{"conversation_id":"%d","text":"继续"}`, id)))
	r.Header.Set("Content-Type", "application/json")
	web.New(t.Context(), app).ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Web回复") {
		t.Fatal(w)
	}
}
