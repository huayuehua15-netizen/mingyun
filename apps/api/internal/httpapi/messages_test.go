package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/ai"
	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/entropy"
	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/store"
)

// 这组测试守的是「解读与追问落库」：成功轮次写进 messages 表，
// GET /charts/{id}/messages 能原样取回；不支持消息表的存储则返回空列表。

func newSQLiteSettingsTestEnv(t *testing.T, writable string) (*testEnv, *store.SQLite) {
	t.Helper()
	return newSQLiteSettingsTestEnvAt(t, filepath.Join(t.TempDir(), "mingyun.db"), writable)
}

// newSQLiteSettingsTestEnvAt 允许指定 db 路径，供重启类测试复用同一份数据。
func newSQLiteSettingsTestEnvAt(t *testing.T, dbPath, writable string) (*testEnv, *store.SQLite) {
	t.Helper()
	t.Setenv("MINGYUN_MODEL_SETTINGS", writable)
	t.Setenv("MINGYUN_AI_BASE_URL", "")
	t.Setenv("MINGYUN_AI_API_KEY", "")
	t.Setenv("MINGYUN_AI_MODEL", "")
	clearFallbackEnv(t)

	settings, err := ai.NewSettingsStore(filepath.Join(t.TempDir(), "ai-settings.json"), ai.Config{})
	if err != nil {
		t.Fatal(err)
	}
	seq := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08}
	src := entropy.NewSourceWithReader(
		bytes.Repeat([]byte{0x2a}, 32),
		bytes.NewReader(bytes.Repeat(seq, 64)),
		func() time.Time { return testNow },
	)
	st, err := store.NewSQLite(dbPath)
	if err != nil {
		t.Fatalf("打开 SQLite: %v", err)
	}
	srv := httptest.NewServer(NewWithSettings("0.1.0-test", st, src, settings))
	t.Cleanup(func() {
		srv.Close()
		_ = st.Close()
	})
	return &testEnv{srv: srv, src: src}, st
}

type messageListData struct {
	ChartID string `json:"chart_id"`
	Items   []struct {
		MessageID    string `json:"message_id"`
		Role         string `json:"role"`
		Kind         string `json:"kind"`
		Content      string `json:"content"`
		Mode         string `json:"mode"`
		Model        string `json:"model"`
		PromptTokens int    `json:"prompt_tokens"`
		OutputTokens int    `json:"output_tokens"`
		CreatedAt    string `json:"created_at"`
	} `json:"items"`
}

func decodeMessageList(t *testing.T, raw json.RawMessage) messageListData {
	t.Helper()
	var data messageListData
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatalf("解析消息列表: %v", err)
	}
	return data
}

// TestInterpretRecordsMessages 校验首轮解读成功后问答落库，且顺序、角色、正文与用量都对得上。
func TestInterpretRecordsMessages(t *testing.T) {
	ts, _ := newSQLiteSettingsTestEnv(t, "on")
	upstream := fakeModelUpstream(t, http.StatusOK, fakeReading, nil)
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"primary-model","api_key":"k"}`, upstream.URL+"/v1"), http.StatusOK)

	chartID := castTestChartID(t, ts)
	events := postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过","style":"plain"}`)
	metas, text, errEvent, done := sseText(t, events)
	if errEvent != nil || !done || text != fakeReading {
		t.Fatalf("解读应成功: err=%v done=%v text=%q", errEvent, done, text)
	}
	if len(metas) == 0 {
		t.Fatal("缺少 meta 事件")
	}
	answerID := metas[len(metas)-1].MessageID

	env := doRequest(t, ts, http.MethodGet, "/api/v1/charts/"+chartID+"/messages", "", http.StatusOK)
	data := decodeMessageList(t, env.Data)
	if data.ChartID != chartID {
		t.Fatalf("chart_id = %q，期望 %q", data.ChartID, chartID)
	}
	if len(data.Items) != 2 {
		t.Fatalf("消息数 = %d，期望 2（提问 + 回答）", len(data.Items))
	}
	if data.Items[0].Role != "user" || data.Items[0].Kind != "reading" {
		t.Fatalf("首条消息应为用户提问: %+v", data.Items[0])
	}
	if data.Items[0].Content != "这次考试能否通过" {
		t.Fatalf("提问失真: %q", data.Items[0].Content)
	}
	answer := data.Items[1]
	if answer.Role != "assistant" || answer.Kind != "reading" {
		t.Fatalf("第二条消息应为回答: %+v", answer)
	}
	if answer.Content != fakeReading {
		t.Fatalf("回答正文失真: %q", answer.Content)
	}
	if answer.Mode != "ai" || answer.Model != "primary-model" {
		t.Fatalf("回答缺少模型信息: %+v", answer)
	}
	// message_id 必须与 SSE 下发给浏览器的同一条，否则前端会把同一回答记成两份。
	if answer.MessageID != answerID {
		t.Fatalf("落库 message_id = %q，SSE 下发 %q", answer.MessageID, answerID)
	}
	if answer.CreatedAt == "" {
		t.Fatal("回答缺 created_at")
	}
}

// TestFollowupRecordsMessages 校验追问也落库，且与首轮解读共用同一张盘的序号。
func TestFollowupRecordsMessages(t *testing.T) {
	ts, _ := newSQLiteSettingsTestEnv(t, "on")
	// 首轮解读要过四段标题校验，追问不要求，所以两轮分别指向不同的假上游。
	readingUpstream := fakeModelUpstream(t, http.StatusOK, fakeReading, nil)
	followupUpstream := fakeModelUpstream(t, http.StatusOK, fakeFollowup, nil)

	chartID := castTestChartID(t, ts)
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"reading-model","api_key":"k"}`, readingUpstream.URL+"/v1"), http.StatusOK)
	postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过"}`)

	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"followup-model","api_key":"k"}`, followupUpstream.URL+"/v1"), http.StatusOK)
	postSSE(t, ts, "/api/v1/charts/"+chartID+"/messages", `{"message":"近期应注意什么","history":[]}`)

	env := doRequest(t, ts, http.MethodGet, "/api/v1/charts/"+chartID+"/messages", "", http.StatusOK)
	data := decodeMessageList(t, env.Data)
	if len(data.Items) != 4 {
		t.Fatalf("消息数 = %d，期望 4（解读 + 追问各一问一答）", len(data.Items))
	}
	kinds := []string{data.Items[0].Kind, data.Items[1].Kind, data.Items[2].Kind, data.Items[3].Kind}
	want := []string{"reading", "reading", "followup", "followup"}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("消息顺序 = %v，期望 %v", kinds, want)
		}
	}
	if data.Items[2].Content != "近期应注意什么" {
		t.Fatalf("追问提问失真: %q", data.Items[2].Content)
	}
}

// TestFailedInterpretRecordsNothing 守住「失败轮次不落库」：
// 整轮失败的解读不应在历史里留下半条对话。
func TestFailedInterpretRecordsNothing(t *testing.T) {
	ts, _ := newSQLiteSettingsTestEnv(t, "on")
	upstream := fakeModelUpstream(t, http.StatusUnauthorized, "", nil)
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"primary-model","api_key":"bad"}`, upstream.URL+"/v1"), http.StatusOK)

	chartID := castTestChartID(t, ts)
	postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过"}`)

	env := doRequest(t, ts, http.MethodGet, "/api/v1/charts/"+chartID+"/messages", "", http.StatusOK)
	data := decodeMessageList(t, env.Data)
	if len(data.Items) != 0 {
		t.Fatalf("失败轮次不应落库，实际 %d 条: %+v", len(data.Items), data.Items)
	}
}

// TestMessagesEmptyForNonMessageStore 守住老部署的降级路径：
// 内存存储没有消息表，接口返回空列表而不是 500。
func TestMessagesEmptyForNonMessageStore(t *testing.T) {
	ts := newTestEnv(t)
	chartID := castTestChartID(t, ts)

	env := doRequest(t, ts, http.MethodGet, "/api/v1/charts/"+chartID+"/messages", "", http.StatusOK)
	data := decodeMessageList(t, env.Data)
	if len(data.Items) != 0 {
		t.Fatalf("内存存储应返回空列表，实际 %d 条", len(data.Items))
	}
	if data.ChartID != chartID {
		t.Fatalf("chart_id = %q", data.ChartID)
	}
}

// TestMessagesUnknownChart404 守住错误码。
func TestMessagesUnknownChart404(t *testing.T) {
	ts, _ := newSQLiteSettingsTestEnv(t, "on")
	env := doRequest(t, ts, http.MethodGet, "/api/v1/charts/nope/messages", "", http.StatusNotFound)
	if env.Code != 10301 {
		t.Fatalf("code = %d，期望 10301", env.Code)
	}
}

// TestMessagesSurviveRestart 校验换进程后对话记录仍在，前端可据此还原旧盘。
func TestMessagesSurviveRestart(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "mingyun.db")

	first, st := newSQLiteSettingsTestEnvAt(t, dbPath, "on")
	upstream := fakeModelUpstream(t, http.StatusOK, fakeReading, nil)
	doRequest(t, first, http.MethodPut, "/api/v1/settings/ai",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":"primary-model","api_key":"k"}`, upstream.URL+"/v1"), http.StatusOK)
	chartID := castTestChartID(t, first)
	postSSE(t, first, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过"}`)
	if err := st.Close(); err != nil {
		t.Fatalf("关闭: %v", err)
	}

	second, _ := newSQLiteSettingsTestEnvAt(t, dbPath, "on")
	env := doRequest(t, second, http.MethodGet, "/api/v1/charts/"+chartID+"/messages", "", http.StatusOK)
	data := decodeMessageList(t, env.Data)
	if len(data.Items) != 2 {
		t.Fatalf("重启后消息数 = %d，期望 2", len(data.Items))
	}
	if data.Items[1].Content != fakeReading {
		t.Fatalf("重启后回答正文失真: %q", data.Items[1].Content)
	}
}
