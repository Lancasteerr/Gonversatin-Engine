package web

import (
	"encoding/json"
	"net/http"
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
