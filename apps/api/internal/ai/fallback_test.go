package ai

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"429", &UpstreamError{Status: http.StatusTooManyRequests, Message: "rate limited"}, true},
		{"408", &UpstreamError{Status: http.StatusRequestTimeout}, true},
		{"500", &UpstreamError{Status: http.StatusInternalServerError}, true},
		{"503", &UpstreamError{Status: http.StatusServiceUnavailable}, true},
		{"401 不切", &UpstreamError{Status: http.StatusUnauthorized}, false},
		{"403 不切", &UpstreamError{Status: http.StatusForbidden}, false},
		{"404 不切", &UpstreamError{Status: http.StatusNotFound}, false},
		{"400 不切", &UpstreamError{Status: http.StatusBadRequest}, false},
		{"流内 error 切", &StreamError{Message: "overloaded"}, true},
		{"连接失败 切", fmt.Errorf("连接模型服务失败: %w", &net.OpError{Op: "dial", Err: errors.New("connection refused")}), true},
		{"超时 切", context.DeadlineExceeded, true},
		{"浏览器断开 不切", context.Canceled, false},
		{"连接中途断开 切", fmt.Errorf("读取模型流失败: %w", io.ErrUnexpectedEOF), true},
		{"响应解析失败 不切", fmt.Errorf("解析模型流失败: %w", errors.New("invalid character")), false},
		{"旧式纯文本错误 不再按字符串猜", errors.New("模型服务返回 429: rate limited"), false},
		{"nil", nil, false},
	}
	for _, tt := range tests {
		if got := IsRetryable(tt.err); got != tt.want {
			t.Errorf("%s: IsRetryable = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestUpstreamErrorTextKeepsStatusCode(t *testing.T) {
	err := &UpstreamError{Status: 429, Message: "rate limited"}
	if got := err.Error(); got != "模型服务返回 429: rate limited" {
		t.Fatalf("错误文案 = %q", got)
	}
}

// fakeUpstream 返回一个 OpenAI 兼容的假上游；status 非 2xx 时直接返回该状态码。
func fakeUpstream(t *testing.T, status int, content string, hits *int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits != nil {
			atomic.AddInt32(hits, 1)
		}
		if status != http.StatusOK {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			fmt.Fprintf(w, `{"error":{"message":"upstream says no"}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q},\"finish_reason\":\"stop\"}]}\n\n", content)
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
}

func fallbackTestClient(url string, model string, timeout time.Duration) *Client {
	return NewClient(Config{BaseURL: url + "/v1", APIKey: "test-key", Model: model, Timeout: timeout, MaxTokens: 200, Temperature: 0.5})
}

func TestStreamWithFallbackSwitchesOn429(t *testing.T) {
	var primaryHits, fallbackHits int32
	primary := fakeUpstream(t, http.StatusTooManyRequests, "", &primaryHits)
	fallback := fakeUpstream(t, http.StatusOK, "备用线路正文", &fallbackHits)
	defer primary.Close()
	defer fallback.Close()

	primaryClient := fallbackTestClient(primary.URL, "primary-model", 5*time.Second)
	fallbackClient := fallbackTestClient(fallback.URL, "fallback-model", 5*time.Second)

	routed, err := StreamWithFallback(context.Background(), primaryClient, fallbackClient, []Message{{Role: "user", Content: "hi"}}, 300)
	if err != nil {
		t.Fatal(err)
	}
	if !routed.Fallback || routed.Client != fallbackClient {
		t.Fatalf("应切换到备用线路，实际 fallback=%v client=%p", routed.Fallback, routed.Client)
	}
	if routed.Text != "备用线路正文" {
		t.Fatalf("正文 = %q", routed.Text)
	}
	var upstream *UpstreamError
	if !errors.As(routed.PrimaryError, &upstream) || upstream.Status != 429 {
		t.Fatalf("主线路错误应为 429 UpstreamError，实际 %v", routed.PrimaryError)
	}
	if primaryHits != 1 || fallbackHits != 1 {
		t.Fatalf("各线路只应调用一次，实际 primary=%d fallback=%d", primaryHits, fallbackHits)
	}
	if routed.FinishReason != "stop" {
		t.Fatalf("finish_reason = %q", routed.FinishReason)
	}
}

func TestStreamWithFallbackPrimaryWins(t *testing.T) {
	var fallbackHits int32
	primary := fakeUpstream(t, http.StatusOK, "主线路正文", nil)
	fallback := fakeUpstream(t, http.StatusOK, "备用线路正文", &fallbackHits)
	defer primary.Close()
	defer fallback.Close()

	routed, err := StreamWithFallback(context.Background(),
		fallbackTestClient(primary.URL, "primary-model", 5*time.Second),
		fallbackTestClient(fallback.URL, "fallback-model", 5*time.Second),
		[]Message{{Role: "user", Content: "hi"}}, 300)
	if err != nil {
		t.Fatal(err)
	}
	if routed.Fallback || routed.PrimaryError != nil || routed.Text != "主线路正文" {
		t.Fatalf("主线路正常时不应切换，实际 %+v", routed)
	}
	if fallbackHits != 0 {
		t.Fatalf("备用线路不应被调用，实际 %d 次", fallbackHits)
	}
}

func TestStreamWithFallbackNoSwitchOn401(t *testing.T) {
	var fallbackHits int32
	primary := fakeUpstream(t, http.StatusUnauthorized, "", nil)
	fallback := fakeUpstream(t, http.StatusOK, "备用线路正文", &fallbackHits)
	defer primary.Close()
	defer fallback.Close()

	routed, err := StreamWithFallback(context.Background(),
		fallbackTestClient(primary.URL, "primary-model", 5*time.Second),
		fallbackTestClient(fallback.URL, "fallback-model", 5*time.Second),
		[]Message{{Role: "user", Content: "hi"}}, 300)
	if err == nil {
		t.Fatal("401 应返回错误")
	}
	var upstream *UpstreamError
	if !errors.As(err, &upstream) || upstream.Status != 401 {
		t.Fatalf("应保留主线路 401 错误，实际 %v", err)
	}
	if routed.Fallback || routed.Text != "" {
		t.Fatalf("鉴权失败不应切换，实际 %+v", routed)
	}
	if fallbackHits != 0 {
		t.Fatalf("备用线路不应被调用，实际 %d 次", fallbackHits)
	}
}

func TestStreamWithFallbackBothFail(t *testing.T) {
	primary := fakeUpstream(t, http.StatusInternalServerError, "", nil)
	fallback := fakeUpstream(t, http.StatusBadGateway, "", nil)
	defer primary.Close()
	defer fallback.Close()

	routed, err := StreamWithFallback(context.Background(),
		fallbackTestClient(primary.URL, "primary-model", 5*time.Second),
		fallbackTestClient(fallback.URL, "fallback-model", 5*time.Second),
		[]Message{{Role: "user", Content: "hi"}}, 300)
	if err == nil {
		t.Fatal("两条线路都失败应返回错误")
	}
	if !routed.Fallback || routed.PrimaryError == nil || routed.Text != "" {
		t.Fatalf("应标记已尝试备用线路，实际 fallback=%v primary=%v text=%q", routed.Fallback, routed.PrimaryError, routed.Text)
	}
	var upstream *UpstreamError
	if !errors.As(err, &upstream) || upstream.Status != 502 {
		t.Fatalf("返回的应是备用线路的错误，实际 %v", err)
	}
}

func TestStreamWithFallbackDropsPrimaryFragments(t *testing.T) {
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"主线路半截\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"error\":{\"message\":\"upstream overloaded\"}}\n\n")
	}))
	fallback := fakeUpstream(t, http.StatusOK, "备用线路正文", nil)
	defer primary.Close()
	defer fallback.Close()

	routed, err := StreamWithFallback(context.Background(),
		fallbackTestClient(primary.URL, "primary-model", 5*time.Second),
		fallbackTestClient(fallback.URL, "fallback-model", 5*time.Second),
		[]Message{{Role: "user", Content: "hi"}}, 300)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(routed.Text, "主线路半截") || routed.Text != "备用线路正文" {
		t.Fatalf("主线路的半截正文必须丢弃，实际 %q", routed.Text)
	}
	var streamErr *StreamError
	if !errors.As(routed.PrimaryError, &streamErr) {
		t.Fatalf("主线路错误应为 StreamError，实际 %v", routed.PrimaryError)
	}
}

func TestStreamWithFallbackOnTimeout(t *testing.T) {
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 慢于 300ms 的超时即可触发切换；不必等待连接断开，避免 handler 挂住。
		time.Sleep(1500 * time.Millisecond)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	fallback := fakeUpstream(t, http.StatusOK, "备用线路正文", nil)
	defer primary.Close()
	defer fallback.Close()

	routed, err := StreamWithFallback(context.Background(),
		fallbackTestClient(primary.URL, "primary-model", 300*time.Millisecond),
		fallbackTestClient(fallback.URL, "fallback-model", 5*time.Second),
		[]Message{{Role: "user", Content: "hi"}}, 300)
	if err != nil {
		t.Fatal(err)
	}
	if !routed.Fallback || routed.Text != "备用线路正文" {
		t.Fatalf("主线路超时后应切到备用线路，实际 %+v", routed)
	}
	if !errors.Is(routed.PrimaryError, context.DeadlineExceeded) {
		t.Fatalf("主线路错误应为超时，实际 %v", routed.PrimaryError)
	}
}

func TestStreamWithFallbackCanceledContext(t *testing.T) {
	var fallbackHits int32
	primary := fakeUpstream(t, http.StatusTooManyRequests, "", nil)
	fallback := fakeUpstream(t, http.StatusOK, "备用线路正文", &fallbackHits)
	defer primary.Close()
	defer fallback.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := StreamWithFallback(ctx,
		fallbackTestClient(primary.URL, "primary-model", 5*time.Second),
		fallbackTestClient(fallback.URL, "fallback-model", 5*time.Second),
		[]Message{{Role: "user", Content: "hi"}}, 300)
	if err == nil {
		t.Fatal("已取消的请求应返回错误")
	}
	if fallbackHits != 0 {
		t.Fatalf("浏览器已断开时不应再打备用线路，实际 %d 次", fallbackHits)
	}
}

func TestStreamWithFallbackWithoutFallbackClient(t *testing.T) {
	primary := fakeUpstream(t, http.StatusServiceUnavailable, "", nil)
	defer primary.Close()

	routed, err := StreamWithFallback(context.Background(),
		fallbackTestClient(primary.URL, "primary-model", 5*time.Second), nil,
		[]Message{{Role: "user", Content: "hi"}}, 300)
	if err == nil || routed.Fallback {
		t.Fatalf("没有备用线路时应直接返回主线路错误，实际 err=%v fallback=%v", err, routed.Fallback)
	}
}

func TestLoadFallbackConfig(t *testing.T) {
	t.Setenv("MINGYUN_AI_FALLBACK_BASE_URL", " https://api.moonshot.cn/v1 ")
	t.Setenv("MINGYUN_AI_FALLBACK_API_KEY", " sk-fallback ")
	t.Setenv("MINGYUN_AI_FALLBACK_MODEL", " kimi-k2 ")
	t.Setenv("MINGYUN_AI_TIMEOUT", "45s")
	t.Setenv("MINGYUN_AI_TEMPERATURE", "0.7")
	cfg := LoadFallbackConfig()
	if cfg.BaseURL != "https://api.moonshot.cn/v1" || cfg.APIKey != "sk-fallback" || cfg.Model != "kimi-k2" {
		t.Fatalf("备用线路环境变量 = %+v", cfg)
	}
	if cfg.Timeout != 45*time.Second || cfg.Temperature != 0.7 {
		t.Fatalf("备用线路应沿用主线路的超时与温度，实际 %+v", cfg)
	}
	t.Setenv("MINGYUN_AI_FALLBACK_MODEL", "")
	if LoadFallbackConfig().Enabled() {
		t.Fatal("缺少模型名时备用线路不应启用")
	}
}
