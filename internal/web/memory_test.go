package web

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"gonversatin/internal/snapshot"
)

// 仅展示发布后的主题树，读取失败不应伪装成空快照。
func TestSnapshotResponse(t *testing.T) {
	for _, c := range []struct {
		tree   snapshot.Tree
		err    error
		status int
		body   string
	}{
		{nil, nil, 200, "[]"},
		{snapshot.Tree{{ID: "a", Title: "根", Children: snapshot.Tree{{ID: "b", Title: "子"}}}}, nil, 200, `[{"id":"a","title":"根","children":[{"id":"b","title":"子"}]}]`},
		{nil, errors.New("private"), 500, `{"error":"处理请求失败"}`},
	} {
		h := memoryHandler(func(context.Context) (snapshot.Tree, error) { return c.tree, c.err })
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest("GET", "/", nil))
		if w.Code != c.status || strings.TrimSpace(w.Body.String()) != c.body {
			t.Fatal(w)
		}
	}
}
