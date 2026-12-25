package httpapi

import (
	"net/http"
	"strings"
)

// WithCORS 为浏览器跨源调用加白名单。
//
// PC 端走 Nginx 同源反代，默认不需要 CORS；这里只在显式配置了来源时生效，
// 传空列表直接返回原 handler，行为与没有这个中间件完全一致。
//
// 移动端（Capacitor 套壳）与本地调试需要直连 api 域名，因此列出的来源要
// 允许 Authorization、X-Device-Id（配额主体）与自定义头，并把 X-Request-Id 暴露给前端日志。
func WithCORS(next http.Handler, origins []string) http.Handler {
	allowed := make(map[string]bool, len(origins))
	wildcard := false
	for _, o := range origins {
		o = strings.TrimSpace(o)
		if o == "" {
			continue
		}
		if o == "*" {
			wildcard = true
			continue
		}
		allowed[o] = true
	}
	if !wildcard && len(allowed) == 0 {
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		ok := false
		if origin != "" {
			if wildcard {
				ok = true
			} else {
				ok = allowed[origin]
			}
		}
		if !ok {
			// 不在白名单的跨源请求：不写任何 CORS 头，浏览器自行拦截。
			next.ServeHTTP(w, r)
			return
		}

		h := w.Header()
		if wildcard {
			// 通配来源不能配 Allow-Credentials，否则浏览器直接拒绝。
			h.Set("Access-Control-Allow-Origin", "*")
		} else {
			h.Set("Access-Control-Allow-Origin", origin)
			h.Add("Vary", "Origin")
		}
		h.Set("Access-Control-Expose-Headers", "X-Request-Id")

		if r.Method == http.MethodOptions {
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-Id, X-Device-Id")
			h.Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
