// Package web 将本机 HTTP 请求转换为引擎调用和只读查询。
package web

import (
	"context"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"gonversatin/internal/chat"
)

// 默认不打印 Gin 路由表，调试时可以显式设置 GIN_MODE。
func init() {
	if os.Getenv(gin.EnvGinMode) == "" {
		gin.SetMode(gin.ReleaseMode)
	}
}

// New 只接受本机访问，同源前端可以通过开发服务器代理这些路径。
func New(service context.Context, app *chat.App) http.Handler {
	router := gin.New()
	router.RedirectTrailingSlash = false
	router.HandleMethodNotAllowed = true
	router.NoRoute(gin.WrapF(http.NotFound))
	router.NoMethod(func(c *gin.Context) {
		http.Error(c.Writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	})

	get(router, "/health", gin.WrapF(health))
	api := router.Group("/api")
	get(api, "/settings", gin.WrapF(settingsHandler(app)))
	get(api, "/tools", gin.WrapF(toolsHandler(app)))
	api.POST("/chat", gin.WrapF(chatHandler(service, app.Agent.Limits, app.Store.ResolveConversation, app.Agent.Run)))
	get(api, "/conversations", gin.WrapF(conversationsHandler(app.Store.Conversations)))
	messages := messagesHandler(app.Store.Transcript)
	get(api, "/conversations/:id/messages", func(c *gin.Context) {
		// 过渡期间仍由原处理器从标准库请求中读取会话 ID。
		c.Request.SetPathValue("id", c.Param("id"))
		messages(c.Writer, c.Request)
	})
	get(api, "/memory/snapshot", gin.WrapF(memoryHandler(app.Store.PublishedSnapshot)))
	return protect(normalizePath(router))
}

// GET 与 HEAD 共用处理器，由 HTTP 服务在发送 HEAD 响应时省略正文。
func get(group gin.IRoutes, path string, handler gin.HandlerFunc) {
	group.GET(path, handler)
	group.HEAD(path, handler)
}
