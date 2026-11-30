package httpapi

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/ai"
)

type aiFallbackData struct {
	Enabled      bool   `json:"enabled"`
	ProviderID   string `json:"provider_id"`
	ProviderName string `json:"provider_name"`
	Provider     string `json:"provider"`
	Model        string `json:"model"`
	BaseURL      string `json:"base_url"`
	HasKey       bool   `json:"has_key"`
	KeyHint      string `json:"key_hint"`
	KeyEncrypted bool   `json:"key_encrypted"`
	Source       string `json:"source"`
}

func decodeFallbackData(t *testing.T, raw json.RawMessage) aiFallbackData {
	t.Helper()
	var outer struct {
		Fallback json.RawMessage `json:"fallback"`
	}
	if err := json.Unmarshal(raw, &outer); err != nil {
		t.Fatal(err)
	}
	var data aiFallbackData
	if err := json.Unmarshal(outer.Fallback, &data); err != nil {
		t.Fatalf("设置响应缺少 fallback 字段: %v", err)
	}
	return data
}

type sseEvent struct {
	Event string
	Data  json.RawMessage
}

func readSSE(t *testing.T, body io.Reader) []sseEvent {
	t.Helper()
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	var events []sseEvent
	var cur sseEvent
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "event:"):
			cur.Event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		case strings.HasPrefix(line, "data:"):
			cur.Data = json.RawMessage(strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		case line == "":
			if cur.Event != "" || len(cur.Data) > 0 {
				events = append(events, cur)
			}
			cur = sseEvent{}
		}
	}
	if cur.Event != "" || len(cur.Data) > 0 {
		events = append(events, cur)
	}
	return events
}

func sseText(t *testing.T, events []sseEvent) (meta []interpretMeta, text string, errEvent *interpretError, done bool) {
	t.Helper()
	for _, ev := range events {
		switch ev.Event {
		case "meta":
			var m interpretMeta
			if err := json.Unmarshal(ev.Data, &m); err != nil {
				t.Fatal(err)
			}
			meta = append(meta, m)
		case "delta":
			var d interpretDelta
			if err := json.Unmarshal(ev.Data, &d); err != nil {
				t.Fatal(err)
			}
			text += d.Text
		case "error":
			var e interpretError
			if err := json.Unmarshal(ev.Data, &e); err != nil {
				t.Fatal(err)
			}
			errEvent = &e
		case "done":
			done = true
		}
	}
	return meta, text, errEvent, done
}

// fakeModelUpstream 一个 OpenAI 兼容的假上游：status 非 2xx 时返回错误体，否则回一段固定正文。
func fakeModelUpstream(t *testing.T, status int, content string, hits *int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits != nil {
			atomic.AddInt32(hits, 1)
		}
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		if status != http.StatusOK {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			fmt.Fprint(w, `{"error":{"message":"upstream says no"}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q},\"finish_reason\":\"stop\"}]}\n\n", content)
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	t.Cleanup(srv.Close)
	return srv
}

const (
	fakeReading  = "## 盘面要点\n盘面所列即为本卦依据，先看整体再谈细节。\n## 断语\n事情可以按部就班推进，不必急于求成。\n## 应期与走向\n近期以观察为主，走势平稳。\n## 建议\n先把手头的事做扎实，再谈其余。"
	fakeFollowup = "按这张盘看，近期宜稳不宜急，先把节奏放慢，再逐步推进。"
)

func castTestChartID(t *testing.T, ts *testEnv) string {
	t.Helper()
	body := `{"mode":"manual","question":"这次考试能否通过","at":"2026-11-25T14:30:00+08:00","lines":["少阳","少阳","少阳","少阳","少阳","少阳"]}`
	env := doRequest(t, ts, http.MethodPost, "/api/v1/charts/liuyao/cast", body, http.StatusOK)
	var view chartView
	if err := json.Unmarshal(env.Data, &view); err != nil {
		t.Fatal(err)
	}
	return view.ChartID
}

func postSSE(t *testing.T, ts *testEnv, path, body string) []sseEvent {
	t.Helper()
	resp, err := http.Post(ts.srv.URL+path, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s 状态码 = %d", path, resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("%s Content-Type = %q", path, ct)
	}
	return readSSE(t, resp.Body)
}

func clearFallbackEnv(t *testing.T) {
	t.Helper()
	t.Setenv("MINGYUN_AI_FALLBACK_BASE_URL", "")
	t.Setenv("MINGYUN_AI_FALLBACK_API_KEY", "")
	t.Setenv("MINGYUN_AI_FALLBACK_MODEL", "")
}

func TestAIFallbackSettingsCRUD(t *testing.T) {
	ts, settings, path := newSettingsTestEnv(t, "on")
	clearFallbackEnv(t)

	env := doRequest(t, ts, http.MethodGet, "/api/v1/settings/ai", "", http.StatusOK)
	if data := decodeFallbackData(t, env.Data); data.Enabled || data.Source != "none" {
		t.Fatalf("初始备用线路 = %+v", data)
	}

	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai", `{"provider_id":"deepseek","model":"deepseek-chat","api_key":"sk-primary"}`, http.StatusOK)
	env = doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai/fallback",
		`{"provider_id":"moonshot","model":"kimi-k2","api_key":"sk-fallback-9999"}`, http.StatusOK)
	data := decodeFallbackData(t, env.Data)
	if !data.Enabled || data.ProviderID != "moonshot" || data.Model != "kimi-k2" || data.BaseURL != "https://api.moonshot.cn/v1" {
		t.Fatalf("保存后备用线路 = %+v", data)
	}
	if !data.HasKey || data.KeyHint != "••••9999" || !data.KeyEncrypted || data.Source != "file" {
		t.Fatalf("备用线路 Key 视图 = %+v", data)
	}
	if strings.Contains(string(env.Data), "sk-fallback-9999") || strings.Contains(string(env.Data), "sk-primary") {
		t.Fatal("响应中不应出现明文 Key")
	}
	if cfg := settings.FallbackConfig(); cfg.Model != "kimi-k2" || cfg.APIKey != "sk-fallback-9999" {
		t.Fatalf("运行时备用线路 = %+v", cfg)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte(`"fallback_api_key_cipher"`)) || bytes.Contains(raw, []byte("sk-fallback-9999")) {
		t.Fatalf("配置文件应只含密文: %s", raw)
	}

	env = doRequest(t, ts, http.MethodGet, "/api/v1/settings/ai", "", http.StatusOK)
	if data := decodeFallbackData(t, env.Data); !data.Enabled || data.Model != "kimi-k2" {
		t.Fatalf("GET 备用线路 = %+v", data)
	}

	env = doRequest(t, ts, http.MethodDelete, "/api/v1/settings/ai/fallback", "", http.StatusOK)
	if data := decodeFallbackData(t, env.Data); data.Enabled || settings.FallbackConfig().Enabled() {
		t.Fatalf("撤去后备用线路 = %+v", data)
	}
	raw, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("fallback")) {
		t.Fatalf("撤去后文件不应含备用线路块: %s", raw)
	}
	// 重复撤去是幂等的
	doRequest(t, ts, http.MethodDelete, "/api/v1/settings/ai/fallback", "", http.StatusOK)
}

func TestAIFallbackSettingsLocked(t *testing.T) {
	ts, _, _ := newSettingsTestEnv(t, "off")
	env := doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai/fallback",
		`{"provider_id":"moonshot","model":"kimi-k2","api_key":"sk-x"}`, http.StatusForbidden)
	if env.Code != 30005 {
		t.Fatalf("只读时保存备用线路 code = %d", env.Code)
	}
	env = doRequest(t, ts, http.MethodDelete, "/api/v1/settings/ai/fallback", "", http.StatusForbidden)
	if env.Code != 30005 {
		t.Fatalf("只读时撤去备用线路 code = %d", env.Code)
	}
}

func TestAIFallbackRejectsSameAsPrimary(t *testing.T) {
	ts, _, _ := newSettingsTestEnv(t, "on")
	clearFallbackEnv(t)
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai", `{"provider_id":"deepseek","model":"deepseek-chat","api_key":"sk-primary"}`, http.StatusOK)
	env := doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai/fallback",
		`{"provider_id":"deepseek","model":"deepseek-chat","api_key":"sk-primary"}`, http.StatusBadRequest)
	if !strings.Contains(env.Message, "不能与主线路相同") {
		t.Fatalf("与主线路相同应 400，实际 code=%d message=%q", env.Code, env.Message)
	}
	env = doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai/fallback", `{"provider_id":"moonshot","model":"kimi-k2"}`, http.StatusBadRequest)
	if !strings.Contains(env.Message, "API Key") {
		t.Fatalf("远端备用线路缺 Key 应 400，实际 %q", env.Message)
	}
}

func TestAIFallbackTestConnection(t *testing.T) {
	ts, _, _ := newSettingsTestEnv(t, "on")
	upstream := fakeModelUpstream(t, http.StatusOK, "正常", nil)
	body := fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"fallback-model","api_key":"test-key"}`, upstream.URL+"/v1")
	env := doRequest(t, ts, http.MethodPost, "/api/v1/settings/ai/fallback/test", body, http.StatusOK)
	var data aiTestData
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatal(err)
	}
	if !data.OK || data.Model != "fallback-model" || !strings.Contains(data.Preview, "正常") {
		t.Fatalf("备用线路测试结果 = %+v", data)
	}
}

func TestInterpretSwitchesToFallback(t *testing.T) {
	ts, settings, _ := newSettingsTestEnv(t, "on")
	clearFallbackEnv(t)
	var fallbackHits int32
	primary := fakeModelUpstream(t, http.StatusTooManyRequests, "", nil)
	fallback := fakeModelUpstream(t, http.StatusOK, fakeReading, &fallbackHits)

	primaryBody := fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"primary-model","api_key":"k"}`, primary.URL+"/v1")
	fallbackBody := fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"fallback-model","api_key":"k"}`, fallback.URL+"/v1")
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai", primaryBody, http.StatusOK)
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai/fallback", fallbackBody, http.StatusOK)
	if !settings.FallbackConfig().Enabled() {
		t.Fatal("备用线路应已启用")
	}

	chartID := castTestChartID(t, ts)
	events := postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过","style":"plain"}`)
	metas, text, errEvent, done := sseText(t, events)
	if errEvent != nil {
		t.Fatalf("不应有 error 事件: %+v", errEvent)
	}
	if len(metas) != 2 {
		t.Fatalf("应有两条 meta（主线路 + 切换后补发），实际 %d 条: %+v", len(metas), metas)
	}
	if metas[0].Model != "primary-model" || metas[0].Fallback {
		t.Fatalf("首条 meta = %+v", metas[0])
	}
	if !metas[1].Fallback || metas[1].Model != "fallback-model" || metas[1].PrimaryModel != "primary-model" {
		t.Fatalf("切换后的 meta = %+v", metas[1])
	}
	if want := strings.TrimPrefix(fallback.URL, "http://"); metas[1].Provider != want {
		t.Fatalf("切换后 provider = %q, want %q", metas[1].Provider, want)
	}
	if text != fakeReading {
		t.Fatalf("正文应来自备用线路，实际 %q", text)
	}
	if !done {
		t.Fatal("应以 done 收尾")
	}
	if fallbackHits != 1 {
		t.Fatalf("备用线路应只调用一次，实际 %d", fallbackHits)
	}
}

func TestInterpretPrimaryUnchangedWithoutFallbackConfigured(t *testing.T) {
	ts, _, _ := newSettingsTestEnv(t, "on")
	clearFallbackEnv(t)
	var fallbackHits int32
	primary := fakeModelUpstream(t, http.StatusOK, fakeReading, nil)
	body := fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"primary-model","api_key":"k"}`, primary.URL+"/v1")
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai", body, http.StatusOK)

	chartID := castTestChartID(t, ts)
	events := postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过"}`)
	metas, text, errEvent, done := sseText(t, events)
	if errEvent != nil || len(metas) != 1 || metas[0].Fallback || text != fakeReading || !done {
		t.Fatalf("主线路正常时不应切换: metas=%+v err=%v done=%v", metas, errEvent, done)
	}
	if fallbackHits != 0 {
		t.Fatal("没有配置备用线路时不应调用其他上游")
	}
}

func TestInterpretBothLinesFail(t *testing.T) {
	ts, _, _ := newSettingsTestEnv(t, "on")
	clearFallbackEnv(t)
	var fallbackHits int32
	primary := fakeModelUpstream(t, http.StatusInternalServerError, "", nil)
	fallback := fakeModelUpstream(t, http.StatusBadGateway, "", &fallbackHits)
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"primary-model","api_key":"k"}`, primary.URL+"/v1"), http.StatusOK)
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai/fallback",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"fallback-model","api_key":"k"}`, fallback.URL+"/v1"), http.StatusOK)

	chartID := castTestChartID(t, ts)
	events := postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过"}`)
	metas, text, errEvent, done := sseText(t, events)
	if errEvent == nil || errEvent.Code != 30001 || !strings.Contains(errEvent.Message, "主线路与备用线路") {
		t.Fatalf("两条线路都失败应返回汇总错误，实际 %+v", errEvent)
	}
	if len(metas) != 1 || text != "" || done {
		t.Fatalf("失败时不应下发正文: metas=%+v text=%q done=%v", metas, text, done)
	}
	if fallbackHits != 1 {
		t.Fatalf("备用线路应被尝试一次，实际 %d", fallbackHits)
	}
}

func TestInterpretAuthFailureDoesNotSwitch(t *testing.T) {
	ts, _, _ := newSettingsTestEnv(t, "on")
	clearFallbackEnv(t)
	var fallbackHits int32
	primary := fakeModelUpstream(t, http.StatusUnauthorized, "", nil)
	fallback := fakeModelUpstream(t, http.StatusOK, fakeReading, &fallbackHits)
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"primary-model","api_key":"bad"}`, primary.URL+"/v1"), http.StatusOK)
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai/fallback",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"fallback-model","api_key":"k"}`, fallback.URL+"/v1"), http.StatusOK)

	chartID := castTestChartID(t, ts)
	events := postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过"}`)
	metas, _, errEvent, _ := sseText(t, events)
	if errEvent == nil || !strings.Contains(errEvent.Message, "鉴权失败") {
		t.Fatalf("401 应提示鉴权失败，实际 %+v", errEvent)
	}
	if len(metas) != 1 || fallbackHits != 0 {
		t.Fatalf("鉴权失败不应切换备用线路: metas=%d fallbackHits=%d", len(metas), fallbackHits)
	}
}

func TestFollowupSwitchesToFallback(t *testing.T) {
	ts, _, _ := newSettingsTestEnv(t, "on")
	clearFallbackEnv(t)
	primary := fakeModelUpstream(t, http.StatusServiceUnavailable, "", nil)
	fallback := fakeModelUpstream(t, http.StatusOK, fakeFollowup, nil)
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"primary-model","api_key":"k"}`, primary.URL+"/v1"), http.StatusOK)
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai/fallback",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"fallback-model","api_key":"k"}`, fallback.URL+"/v1"), http.StatusOK)

	chartID := castTestChartID(t, ts)
	events := postSSE(t, ts, "/api/v1/charts/"+chartID+"/messages", `{"message":"近期应注意什么","history":[]}`)
	metas, text, errEvent, done := sseText(t, events)
	if errEvent != nil {
		t.Fatalf("不应有 error 事件: %+v", errEvent)
	}
	if len(metas) != 2 || !metas[1].Fallback || metas[1].Model != "fallback-model" {
		t.Fatalf("追问切换后应有补发 meta: %+v", metas)
	}
	if text != fakeFollowup || !done {
		t.Fatalf("追问正文 = %q done=%v", text, done)
	}
}

func TestInterpretFallbackTimeoutSwitch(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	t.Setenv("MINGYUN_AI_BASE_URL", "")
	t.Setenv("MINGYUN_AI_API_KEY", "")
	t.Setenv("MINGYUN_AI_MODEL", "")
	clearFallbackEnv(t)
	// 把线路超时压短，避免测试等 90 秒默认超时。
	settings, err := ai.NewSettingsStore(filepath.Join(t.TempDir(), "ai-settings.json"), ai.Config{Timeout: 400 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	ts := newSettingsTestServer(t, settings)

	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 慢于 400ms 的超时即可触发切换；不必等待连接断开，避免 handler 挂住。
		time.Sleep(1500 * time.Millisecond)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	t.Cleanup(primary.Close)
	fallback := fakeModelUpstream(t, http.StatusOK, fakeReading, nil)
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"primary-model","api_key":"k"}`, primary.URL+"/v1"), http.StatusOK)
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai/fallback",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"fallback-model","api_key":"k"}`, fallback.URL+"/v1"), http.StatusOK)

	chartID := castTestChartID(t, ts)
	started := time.Now()
	events := postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过"}`)
	metas, text, errEvent, done := sseText(t, events)
	if errEvent != nil || len(metas) != 2 || !metas[1].Fallback || text != fakeReading || !done {
		t.Fatalf("主线路超时后应切备用: metas=%+v err=%v done=%v", metas, errEvent, done)
	}
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Fatalf("超时切换耗时过长: %v", elapsed)
	}
}
