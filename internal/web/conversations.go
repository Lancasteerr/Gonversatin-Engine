package web

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gonversatin/internal/postgres"
)

type conversationItem struct {
	ID        int64     `json:"id,string"`
	Title     string    `json:"title"`
	UpdatedAt time.Time `json:"updated_at"`
}

type page[T any] struct {
	Items []T    `json:"items"`
	Next  string `json:"next_cursor,omitempty"`
}

// 列表和历史使用相同的分页参数，各自解释游标内容。
func pageParams(r *http.Request) (int, string, bool) {
	q := r.URL.Query()
	limit := 20
	if q.Has("limit") {
		n, ok := positiveID(q.Get("limit"))
		if !ok || n > 50 || len(q["limit"]) != 1 {
			return 0, "", false
		}
		limit = int(n)
	}
	return limit, q.Get("cursor"), len(q["cursor"]) <= 1
}

// 时间戳保留数据库精度，同一时刻用会话 ID 做稳定排序。
func conversationsHandler(list func(context.Context, *time.Time, int64, int) ([]postgres.ConversationSummary, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, cursor, ok := pageParams(r)
		var before *time.Time
		var id int64
		if cursor != "" {
			stamp, key, _ := strings.Cut(cursor, "_")
			at, err := time.Parse(time.RFC3339Nano, stamp)
			var valid bool
			id, valid = positiveID(key)
			ok = ok && err == nil && valid
			before = &at
		}
		if !ok {
			fail(w, 400, "无效的分页参数", 0)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		rows, err := list(ctx, before, id, limit+1)
		if err != nil {
			operationError(w, err, 0)
			return
		}
		out := page[conversationItem]{Items: make([]conversationItem, 0, limit)}
		if len(rows) > limit {
			rows = rows[:limit]
			last := rows[limit-1]
			out.Next = last.UpdatedAt.Format(time.RFC3339Nano) + "_" + strconv.FormatInt(last.ID, 10)
		}
		for _, v := range rows {
			out.Items = append(out.Items, conversationItem{v.ID, v.Title, v.UpdatedAt})
		}
		respond(w, http.StatusOK, out)
	}
}
