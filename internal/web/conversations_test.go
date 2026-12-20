package web

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"gonversatin/internal/postgres"
)

// 浏览器只需原样回传游标，最后一页不再返回游标。
func TestConversationCursor(t *testing.T) {
	stamp := time.Unix(42, 123000).UTC()
	h := conversationsHandler(func(_ context.Context, before *time.Time, id int64, n int) ([]postgres.ConversationSummary, error) {
		if n != 2 {
			t.Fatal(n)
		}
		if before == nil {
			return []postgres.ConversationSummary{{ID: 5, UpdatedAt: stamp}, {ID: 4, UpdatedAt: stamp}}, nil
		}
		if !before.Equal(stamp) || id != 5 {
			t.Fatal(before, id)
		}
		return []postgres.ConversationSummary{{ID: 4, UpdatedAt: stamp}}, nil
	})
	var cursor string
	for _, id := range []int64{5, 4} {
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest("GET", "/?limit=1&cursor="+cursor, nil))
		var p page[conversationItem]
		if json.Unmarshal(w.Body.Bytes(), &p) != nil || len(p.Items) != 1 || p.Items[0].ID != id {
			t.Fatal(w)
		}
		cursor = p.Next
	}
	if cursor != "" {
		t.Fatal(cursor)
	}
	for _, q := range []string{"limit=0", "limit=51", "cursor=bad", "limit=1&limit=2"} {
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest("GET", "/?"+q, nil))
		if w.Code != 400 {
			t.Fatal(q)
		}
	}
}
