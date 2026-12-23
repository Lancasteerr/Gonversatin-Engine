package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gonversatin/internal/conversation"
	"gonversatin/internal/modeloutput"
	"gonversatin/internal/postgres"
	"gonversatin/internal/runtime"
)

// 直接构造 HTTP 请求，模拟浏览器提交 JSON。
func postChat(body string) *http.Request {
	r := httptest.NewRequest("POST", "http://localhost/api/chat", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	return r
}

func TestInvalidChatNeverCreatesConversation(t *testing.T) {
	h := chatHandler(t.Context(), runtime.DefaultLimits(), nil, nil)
	for body, want := range map[string]int{
		`{"text":" "}`: 400, `{"text":"a\u0000"}`: 400, `{"text":`: 400,
		`{"text":"ok"}{}`: 400, `{"text":"ok","id":2}`: 400,
		`{"conversation_id":null,"text":"ok"}`:         400,
		`{"conversation_id":1,"text":"ok"}`:            400,
		`{"conversation_id":"0","text":"ok"}`:          400,
		`{"conversation_id":"-1","text":"ok"}`:         400,
		`{"text":"` + strings.Repeat("中", 1366) + `"}`: 413, strings.Repeat("x", 32769): 413,
	} {
		w := runHandler(h, postChat(body))
		if w.Code != want {
			t.Fatalf("长度 %d: %d", len(body), w.Code)
		}
	}
	w := runHandler(h, httptest.NewRequest("POST", "/", nil))
	if w.Code != 415 {
		t.Fatal(w.Code)
	}
}

// 超过请求体上限时，标准库会关闭 HTTP/1.1 连接，避免复用未读完的请求。
func TestChatBodyLimit(t *testing.T) {
	s := httptest.NewServer(testServer(t))
	defer s.Close()
	body := strings.NewReader(strings.Repeat("x", (32<<10)+1))
	res, err := s.Client().Post(s.URL+"/api/chat", "application/json", body)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusRequestEntityTooLarge || !res.Close {
		t.Fatalf("超限请求返回 %d，关闭连接=%t", res.StatusCode, res.Close)
	}
}

// 请求在推理过程中取消，只有服务上下文可以中止已经开始的执行。
func TestChatLifetime(t *testing.T) {
	for _, id := range []int64{0, 42} {
		input := map[string]string{"text": strings.Repeat("中", 1365) + "!"}
		if id > 0 {
			input["conversation_id"] = "42"
		}
		body, _ := json.Marshal(input)
		req, cancel := context.WithCancel(t.Context())
		service, stop := context.WithCancel(t.Context())
		h := chatHandler(service, runtime.DefaultLimits(), func(_ context.Context, got int64) (int64, error) {
			if got != id {
				t.Fatal(got)
			}
			return 42, nil
		}, func(ctx context.Context, got int64, prompt string) (string, error) {
			cancel()
			if ctx.Err() != nil || got != 42 || prompt != input["text"] {
				t.Fatal("执行上下文或输入错误")
			}
			stop()
			if ctx.Err() == nil {
				t.Fatal("服务停止未生效")
			}
			return "回答", nil
		})
		w := runHandler(h, postChat(string(body)).WithContext(req))
		cancel()
		stop()
		if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"conversation_id":"42","reply":"回答"}` {
			t.Fatal(w)
		}
	}
}

func TestChatErrors(t *testing.T) {
	for err, status := range map[error]int{
		conversation.ErrSchemaUnsupported: 502, modeloutput.ErrInvalid: 502,
		postgres.ErrConversationBusy: 409, postgres.ErrConversationMissing: 404,
		context.Canceled: 503, context.DeadlineExceeded: 504, errors.New("private"): 500,
	} {
		h := chatHandler(t.Context(), runtime.DefaultLimits(), func(context.Context, int64) (int64, error) {
			if status == 404 {
				return 0, err
			}
			return 7, nil
		}, func(context.Context, int64, string) (string, error) { return "", err })
		w := runHandler(h, postChat(`{"text":"hello","conversation_id":"7"}`))
		if w.Code != status || strings.Contains(w.Body.String(), "private") || strings.Contains(w.Body.String(), `"conversation_id":"7"`) != (status != 404) {
			t.Fatal(w)
		}
	}
}
