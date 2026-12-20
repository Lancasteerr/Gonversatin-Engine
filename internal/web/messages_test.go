package web

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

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
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/?limit=2", nil)
	r.SetPathValue("id", "5")
	h(w, r)
	var p page[turn]
	if json.Unmarshal(w.Body.Bytes(), &p) != nil || p.Next != "3" || len(p.Items) != 2 || p.Items[0].Seq != 3 || p.Items[1].Seq != 5 || p.Items[1].Reply != nil {
		t.Fatal(w)
	}
	for _, cursor := range []string{"0", "-1", "abc"} {
		r := httptest.NewRequest("GET", "/?cursor="+cursor, nil)
		r.SetPathValue("id", "5")
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != 400 {
			t.Fatal(cursor)
		}
	}
}
