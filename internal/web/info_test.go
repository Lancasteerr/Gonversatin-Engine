package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gonversatin/internal/chat"
	"gonversatin/internal/runtime"
	"gonversatin/internal/tools"
)

// 不挂载数据库和模型，保证只读元信息可独立访问。
func TestInfo(t *testing.T) {
	app := &chat.App{ModelName: "test-model"}
	app.Agent.Context.SnapshotLocation = time.UTC
	app.Agent.Tools = tools.NewRegistry()
	app.Agent.Limits = runtime.DefaultLimits()
	h := New(t.Context(), app)
	for path, want := range map[string]string{
		"/health":       `{"status":"ok"}`,
		"/api/settings": `{"model":"test-model","timezone":"UTC","input_bytes":4096}`,
		"/api/tools":    `[{"name":"multiply","description":"计算两个 32 位整数的乘积。"}]`,
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost"+path, nil))
		if w.Code != 200 || strings.TrimSpace(w.Body.String()) != want || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
			t.Fatal(path, w)
		}
	}
	for _, c := range []struct {
		method, url string
		status      int
	}{
		{"POST", "http://localhost/health", http.StatusMethodNotAllowed},
		{"GET", "http://external.example/api/settings", http.StatusForbidden},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(c.method, c.url, nil))
		if w.Code != c.status {
			t.Fatal(c, w)
		}
	}
}
