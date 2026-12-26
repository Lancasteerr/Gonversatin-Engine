package web

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"gonversatin/internal/chat"
	"gonversatin/internal/postgres"
)

// 路由使用稳定的 Doll ID，分页和写操作同时携带当前会话 ID。
type dollReply struct {
	ID             int64 `json:"id,string"`
	ConversationID int64 `json:"conversation_id,string"`
}

func dollHandler(store *postgres.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()
		d, err := store.GetDoll(ctx)
		if err != nil {
			operationError(c.Writer, err, 0)
			return
		}
		respond(c.Writer, http.StatusOK, dollReply{d.ID, d.ConversationID})
	}
}

// 消息分页与普通对话共用序列化逻辑。每次读取都要带上所属会话，避免混用游标。
func dollMessagesHandler(store *postgres.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		q := c.Request.URL.Query()
		id, ok := positiveID(q.Get("conversation_id"))
		if !ok || len(q["conversation_id"]) != 1 {
			fail(c.Writer, 400, "需要当前会话 ID", 0)
			return
		}
		expected, ok := expectedDoll(c, id)
		if !ok {
			return
		}
		writeMessages(c, expected, store.DollTranscript)
	}
}

func expectedDoll(c *gin.Context, conversationID int64) (postgres.Doll, bool) {
	id, ok := positiveID(c.Param("id"))
	if !ok || conversationID == 0 {
		fail(c.Writer, 400, "需要有效的 Doll ID 和当前会话 ID", 0)
		return postgres.Doll{}, false
	}
	return postgres.Doll{ID: id, ConversationID: conversationID}, true
}

func dollChatHandler(service context.Context, app *chat.App) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, prompt, ok := readPrompt(c.Writer, c.Request, app.Agent.Limits)
		if !ok {
			return
		}
		expected, ok := expectedDoll(c, id)
		if !ok {
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		d, err := app.Store.GetDoll(ctx)
		cancel()
		if err == nil {
			err = d.Check(expected)
		}
		if err != nil {
			operationError(c.Writer, err, 0)
			return
		}
		writeChat(c.Writer, service, d.ConversationID, prompt, app.Agent.RunChat)
	}
}

func resetDollHandler(store *postgres.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			ConversationID string `json:"conversation_id"`
		}
		if !readJSON(c.Writer, c.Request, &req) {
			return
		}
		id, _ := positiveID(req.ConversationID)
		expected, ok := expectedDoll(c, id)
		if !ok {
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()
		d, err := store.ResetDoll(ctx, expected)
		if err != nil {
			operationError(c.Writer, err, 0)
			return
		}
		respond(c.Writer, http.StatusOK, dollReply{d.ID, d.ConversationID})
	}
}
