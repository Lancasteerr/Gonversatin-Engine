package web

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"gonversatin/internal/postgres"
)

type turn struct {
	Tools     []toolStatus `json:"tools,omitempty"`
	Seq       int64        `json:"seq,string"`
	CreatedAt time.Time    `json:"created_at"`
	User      string       `json:"user"`
	Reply     *string      `json:"reply"`
}

// 消息接口只暴露页面需要的字段。读取时倒序定位，输出时恢复自然阅读顺序。
func messagesHandler(read func(context.Context, int64, int64, int) ([]postgres.TranscriptTurn, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := positiveID(c.Param("id"))
		if !ok {
			fail(c.Writer, 400, "无效的会话 ID", 0)
			return
		}
		writeMessages(c, id, read)
	}
}

// 入口提供普通会话 ID 或完整的 Doll 绑定，分页和工具状态展示保持一致。
func writeMessages[T any](c *gin.Context, target T, read func(context.Context, T, int64, int) ([]postgres.TranscriptTurn, error)) {
	limit, cursor, ok := pageParams(c.Request)
	var before int64
	if cursor != "" {
		before, _ = positiveID(cursor)
	}
	if !ok || (cursor != "" && before == 0) {
		fail(c.Writer, 400, "无效的分页参数", 0)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	rows, err := read(ctx, target, before, limit+1)
	if err != nil {
		operationError(c.Writer, err, 0)
		return
	}
	out := page[turn]{Items: make([]turn, 0, limit)}
	if len(rows) > limit {
		rows = rows[:limit]
		out.Next = strconv.FormatInt(rows[limit-1].Seq, 10)
	}
	for i := len(rows) - 1; i >= 0; i-- {
		v := rows[i]
		out.Items = append(out.Items, turn{
			Seq: v.Seq, CreatedAt: v.CreatedAt, User: v.User, Reply: v.Reply,
			Tools: toolStatuses(v.ToolEvents),
		})
	}
	respond(c.Writer, http.StatusOK, out)
}
