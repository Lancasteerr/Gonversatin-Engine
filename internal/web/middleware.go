package web

import (
	"net"
	"net/http"
)

// protect 在进入路由前设置响应头并检查本机访问和跨源请求。
func protect(next http.Handler) http.Handler {
	protected := http.NewCrossOriginProtection().Handler(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// 同时约束 Host，避免外部域名解析到回环地址后读取本机数据。
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if host != "127.0.0.1" && host != "localhost" {
			fail(w, http.StatusForbidden, "仅允许本机访问", 0)
			return
		}
		protected.ServeHTTP(w, r)
	})
}
