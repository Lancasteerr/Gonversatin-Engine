package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"gonversatin/internal/conversation"
	"gonversatin/internal/modeloutput"
	"gonversatin/internal/postgres"
)

// 响应失败时连接可能已断开，不重写响应或重试业务操作。
func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// fail 仅接收面向用户的固定提示，避免透传底层错误。
func fail(w http.ResponseWriter, status int, message string, id int64) {
	respond(w, status, struct {
		Error          string `json:"error"`
		ConversationID int64  `json:"conversation_id,string,omitempty"`
	}{message, id})
}

// 调用失败时可能已提交部分消息，客户端可按已解析出的会话 ID 查询历史。
func operationError(w http.ResponseWriter, err error, id int64) {
	switch {
	case errors.Is(err, modeloutput.ErrInvalid):
		fail(w, http.StatusBadGateway, modeloutput.ErrInvalid.Error(), id)
	case errors.Is(err, conversation.ErrSchemaUnsupported):
		fail(w, http.StatusBadGateway, conversation.ErrSchemaUnsupported.Error(), id)
	case errors.Is(err, postgres.ErrConversationBusy):
		fail(w, 409, "会话正在执行", id)
	case errors.Is(err, postgres.ErrDollReset):
		fail(w, 409, "会话已重置，请重新加载", 0)
	case errors.Is(err, postgres.ErrConversationMissing):
		fail(w, 404, "会话不存在", id)
	case errors.Is(err, context.DeadlineExceeded):
		fail(w, 504, "处理超时", id)
	case errors.Is(err, context.Canceled):
		fail(w, 503, "处理已中断", id)
	default:
		fail(w, 500, "处理请求失败", id)
	}
}
