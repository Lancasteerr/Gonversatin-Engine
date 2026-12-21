package web

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gonversatin/internal/chat"
)

// 探活只检查 HTTP 服务本身，不触发数据库或模型请求。
func health(c *gin.Context) {
	respond(c.Writer, http.StatusOK, map[string]string{"status": "ok"})
}

// 仅构造可公开的配置和工具描述，不序列化完整运行时对象。
func settingsHandler(app *chat.App) gin.HandlerFunc {
	settings := struct {
		Model      string `json:"model"`
		Timezone   string `json:"timezone"`
		InputBytes int    `json:"input_bytes"`
	}{app.ModelName, app.Agent.Context.SnapshotLocation.String(), app.Agent.Limits.InputBytes}
	return func(c *gin.Context) { respond(c.Writer, http.StatusOK, settings) }
}

// 工具列表只包含对外公开的名称和描述。
func toolsHandler(app *chat.App) gin.HandlerFunc {
	type tool struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	list := []tool{}
	for _, d := range app.Agent.Tools.Definitions() {
		list = append(list, tool{d.Name, d.Description})
	}
	return func(c *gin.Context) { respond(c.Writer, http.StatusOK, list) }
}
