// Package web 将本机 HTTP 请求转换为引擎调用和只读查询。
package web

import (
	"context"
	"net/http"

	"gonversatin/internal/chat"
)

// New 只接受本机访问，同源前端可以通过开发服务器代理这些路径。
func New(service context.Context, app *chat.App) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	registerInfo(mux, app)
	mux.HandleFunc("POST /api/chat", chatHandler(service, app.Agent.Limits, app.Store.ResolveConversation, app.Agent.Run))
	mux.HandleFunc("GET /api/conversations", conversationsHandler(app.Store.Conversations))
	mux.HandleFunc("GET /api/conversations/{id}/messages", messagesHandler(app.Store.Transcript))
	mux.HandleFunc("GET /api/memory/snapshot", memoryHandler(app.Store.PublishedSnapshot))
	return protect(mux)
}
