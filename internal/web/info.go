package web

import (
	"net/http"

	"gonversatin/internal/chat"
)

// 探活只检查 HTTP 服务本身，不触发数据库或模型请求。
func health(w http.ResponseWriter, _ *http.Request) {
	respond(w, http.StatusOK, map[string]string{"status": "ok"})
}

// 仅构造可公开的配置和工具描述，不序列化完整运行时对象。
func registerInfo(mux *http.ServeMux, app *chat.App) {
	settings := struct {
		Model      string `json:"model"`
		Timezone   string `json:"timezone"`
		InputBytes int    `json:"input_bytes"`
	}{app.ModelName, app.Agent.Context.SnapshotLocation.String(), app.Agent.Limits.InputBytes}
	mux.HandleFunc("GET /api/settings", func(w http.ResponseWriter, _ *http.Request) { respond(w, http.StatusOK, settings) })
	type tool struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	list := []tool{}
	for _, d := range app.Agent.Tools.Definitions() {
		list = append(list, tool{d.Name, d.Description})
	}
	mux.HandleFunc("GET /api/tools", func(w http.ResponseWriter, _ *http.Request) { respond(w, http.StatusOK, list) })
}
