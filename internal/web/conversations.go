package web

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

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

// 时间戳保留数据库精度，同一时刻用会话 ID 做稳定排序。
func conversationsHandler(list func(context.Context, *time.Time, int64, int) ([]postgres.ConversationSummary, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, cursor, ok := pageParams(c.Request)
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
			fail(c.Writer, 400, "无效的分页参数", 0)
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()
		rows, err := list(ctx, before, id, limit+1)
		if err != nil {
			operationError(c.Writer, err, 0)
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
		respond(c.Writer, http.StatusOK, out)
	}
}
