package web

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"gonversatin/internal/postgres"
)

// 首屏从最近两轮开始，游标指向页内最早的提问。
func TestMessages(t *testing.T) {
	h := messagesHandler(func(_ context.Context, id, before int64, n int) ([]postgres.TranscriptTurn, error) {
		if id != 5 || before != 0 || n != 3 {
			t.Fatal(id, before, n)
		}
		return []postgres.TranscriptTurn{{Seq: 5}, {Seq: 3}, {Seq: 1}}, nil
	})
	// 让 Gin 从实际路径中解析参数，错误的会话 ID 不应进入查询。
	router := gin.New()
	router.GET("/api/conversations/:id/messages", h)
	const path = "/api/conversations/5/messages"
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", path+"?limit=2", nil))
	var p page[turn]
	if json.Unmarshal(w.Body.Bytes(), &p) != nil || p.Next != "3" || len(p.Items) != 2 || p.Items[0].Seq != 3 || p.Items[1].Seq != 5 || p.Items[1].Reply != nil {
		t.Fatal(w)
	}
	for _, cursor := range []string{"0", "-1", "abc"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", path+"?cursor="+cursor, nil))
		if w.Code != 400 {
			t.Fatal(cursor)
		}
	}
}
