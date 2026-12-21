package web

import (
	"net/http/httptest"
	"testing"
)

// 不挂载数据库和模型，保证只读元信息可独立访问。
func TestInfo(t *testing.T) {
	h := testServer(t)
	for path, want := range map[string]string{
		"/health":       `{"status":"ok"}`,
		"/api/settings": `{"model":"test-model","timezone":"UTC","input_bytes":4096}`,
		"/api/tools":    `[{"name":"multiply","description":"计算两个 32 位整数的乘积。"}]`,
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost"+path, nil))
		if w.Code != 200 || w.Body.String() != want+"\n" || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
			t.Fatal(path, w)
		}
	}
}
