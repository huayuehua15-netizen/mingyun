package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 这组测试守两件事：不配白名单时行为与没有中间件完全一致（PC 端不能受影响），
// 配了白名单时预检与实请求都按白名单放行、按名单外拒绝。

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Test-Hit", "1")
		w.WriteHeader(http.StatusOK)
	})
}

func TestWithCORSEmptyOriginsIsPassthrough(t *testing.T) {
	h := WithCORS(okHandler(), nil)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/charts", nil)
	req.Header.Set("Origin", "http://evil.example")
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("状态码 = %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("未配置白名单时不应写 CORS 头，实际 %q", got)
	}
	if rec.Header().Get("X-Test-Hit") != "1" {
		t.Fatal("原 handler 未被执行")
	}
}

func TestWithCORSAllowsListedOrigin(t *testing.T) {
	h := WithCORS(okHandler(), []string{"http://localhost:5173"})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/charts", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	h.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("Allow-Origin = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "X-Request-Id" {
		t.Fatalf("Expose-Headers = %q", got)
	}
	if rec.Header().Get("Vary") == "" {
		t.Fatal("按来源回显时应带 Vary: Origin，否则会被缓存串味")
	}
}

func TestWithCORSRejectsUnlistedOrigin(t *testing.T) {
	h := WithCORS(okHandler(), []string{"http://localhost:5173"})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/charts", nil)
	req.Header.Set("Origin", "https://attacker.example")
	h.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("名单外来源不应拿到 Allow-Origin，实际 %q", got)
	}
}

func TestWithCORSPreflight(t *testing.T) {
	h := WithCORS(okHandler(), []string{"http://localhost:5173"})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/charts/liuyao/cast", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "content-type")
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("预检状态码 = %d，期望 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Methods"); got == "" {
		t.Fatal("预检缺 Allow-Methods")
	}
	if got := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, "X-Device-Id") {
		t.Fatalf("预检 Allow-Headers 未放行 X-Device-Id，实际 %q", got)
	}
	if rec.Header().Get("X-Test-Hit") != "" {
		t.Fatal("预检不应落到业务 handler")
	}
}

func TestWithCORSPreflightUnlistedOrigin(t *testing.T) {
	h := WithCORS(okHandler(), []string{"http://localhost:5173"})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/charts/liuyao/cast", nil)
	req.Header.Set("Origin", "https://attacker.example")
	h.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("名单外预检不应放行，实际 %q", got)
	}
}

func TestWithCORSWildcard(t *testing.T) {
	h := WithCORS(okHandler(), []string{"*"})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("Origin", "https://anywhere.example")
	h.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("通配 Allow-Origin = %q", got)
	}
	// 通配时不能带 credentials，否则浏览器会拒绝整个响应。
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Fatalf("通配不应带 Allow-Credentials，实际 %q", got)
	}
}
