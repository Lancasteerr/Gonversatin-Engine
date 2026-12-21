package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"gonversatin/internal/chat"
	"gonversatin/internal/runtime"
	"gonversatin/internal/tools"
)

// 单独验证处理器时直接注入请求，保留测试构造的上下文和请求体。
func runHandler(h gin.HandlerFunc, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = r
	h(c)
	return w
}

// 不连接数据库和模型。涉及存储的请求应在参数校验阶段返回。
func testServer(t *testing.T) http.Handler {
	t.Helper()
	app := &chat.App{ModelName: "test-model"}
	app.Agent.Context.SnapshotLocation = time.UTC
	app.Agent.Tools = tools.NewRegistry()
	app.Agent.Limits = runtime.DefaultLimits()
	return New(t.Context(), app)
}

// 通过完整入口检查路由、错误正文和安全响应头。
func TestHTTPContract(t *testing.T) {
	h := testServer(t)
	const badPage = "{\"error\":\"无效的分页参数\"}\n"
	const badID = "{\"error\":\"无效的会话 ID\"}\n"
	for _, tc := range []struct {
		method, path string
		status       int
		allow, body  string
	}{
		{"GET", "/%68ealth", 200, "", "{\"status\":\"ok\"}\n"},
		{"GET", "/health/", 404, "", "404 page not found\n"},
		{"POST", "/api/chat/", 404, "", "404 page not found\n"},
		{"GET", "/api%2Fsettings", 404, "", "404 page not found\n"},
		{"POST", "/health", 405, "GET, HEAD", "Method Not Allowed\n"},
		{"GET", "/api/chat", 405, "POST", "Method Not Allowed\n"},
		{"OPTIONS", "/api/conversations/5/messages", 405, "GET, HEAD", "Method Not Allowed\n"},
		{"POST", "/api/chat", 415, "", "{\"error\":\"请使用 application/json\"}\n"},
		{"GET", "/api/conversations?limit=01", 400, "", badPage},
		{"GET", "/api/conversations?cursor=&cursor=", 400, "", badPage},
		{"GET", "/api/conversations/%35/messages?limit=1&limit=2", 400, "", badPage},
		{"GET", "/api/conversations/05/messages", 400, "", badID},
		{"GET", "/api/conversations/5%2F6/messages", 400, "", badID},
		{"GET", "/api/conversations/5%2f6/messages", 400, "", badID},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(tc.method, "http://localhost"+tc.path, nil))
			if w.Code != tc.status || w.Header().Get("Allow") != tc.allow || w.Body.String() != tc.body {
				t.Fatal(w)
			}
			checkSecurityHeaders(t, w.Header())
		})
	}
}

// 使用真实 HTTP 连接，确保 HEAD 返回与 GET 一致的状态和响应头且无正文。
func TestHead(t *testing.T) {
	s := httptest.NewServer(testServer(t))
	defer s.Close()
	for _, path := range []string{"/health", "/api/settings", "/api/tools"} {
		res, err := s.Client().Head(s.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/json; charset=utf-8" || res.ContentLength <= 0 {
			t.Fatal(path, res)
		}
	}
}

// 不同 Go 版本的规范化重定向可能不同，以同一版本的标准库为准。
func TestPathRedirect(t *testing.T) {
	h := testServer(t)
	for _, path := range []string{"", "/api//settings?x=1", "/api/../health", "/api/./chat", "/api//%74ools"} {
		r := httptest.NewRequest("GET", "http://localhost"+path, nil)
		want, got := httptest.NewRecorder(), httptest.NewRecorder()
		http.NewServeMux().ServeHTTP(want, r.Clone(t.Context()))
		h.ServeHTTP(got, r)
		if got.Code != want.Code || got.Header().Get("Location") != want.Header().Get("Location") || got.Body.String() != want.Body.String() {
			t.Fatal(path, got, want)
		}
	}
}

// Host 检查先于跨源检查，两者均先于路由及业务处理。
func TestAccessProtection(t *testing.T) {
	h := testServer(t)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://external.example/api/settings", nil))
	if w.Code != http.StatusForbidden {
		t.Fatal(w)
	}
	for _, host := range []string{"external.example", "localhost:8080", "127.0.0.1:8080"} {
		r := postChat(`{"text":"hello"}`)
		r.Host = host
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal(host, w)
		}
		if host == "external.example" {
			if w.Body.String() != "{\"error\":\"仅允许本机访问\"}\n" {
				t.Fatal(w)
			}
		} else if w.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
			t.Fatal(w)
		}
		checkSecurityHeaders(t, w.Header())
	}
}

func checkSecurityHeaders(t *testing.T, header http.Header) {
	t.Helper()
	if header.Get("Cache-Control") != "no-store" || header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal(header)
	}
}
