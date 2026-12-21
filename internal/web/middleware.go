package web

import (
	"net"
	"net/http"
	"net/url"
	"strings"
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

// normalizePath 保持标准库的路径规范化顺序，先检查原始路径，再按段解码。
func normalizePath(next http.Handler) http.Handler {
	// 仅借用当前 Go 版本的重定向处理，不在此注册业务路由。
	var redirects http.ServeMux
	keepSlash := strings.NewReplacer("%2F", "%252F", "%2f", "%252f")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		escaped := r.URL.EscapedPath()
		if r.RequestURI == "*" || (r.Method != http.MethodConnect && needsRedirect(escaped)) {
			redirects.ServeHTTP(w, r)
			return
		}
		// Gin 按解码后的斜杠分段，保留段内的 %2F 可避免它变成路径分隔符。
		if r.URL.RawPath != "" && strings.Count(escaped, "/") != strings.Count(r.URL.Path, "/") {
			r = r.Clone(r.Context())
			r.URL.Path, _ = url.PathUnescape(keepSlash.Replace(escaped))
			r.URL.RawPath = ""
		}
		next.ServeHTTP(w, r)
	})
}

// 路径需要以斜杠开头，单个尾斜杠保留给路由判断。
func needsRedirect(path string) bool {
	if !strings.HasPrefix(path, "/") || strings.Contains(path, "//") {
		return true
	}
	for segment := range strings.SplitSeq(path, "/") {
		if segment == "." || segment == ".." {
			return true
		}
	}
	return false
}
