package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/entropy"
	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/store"
)

// 这组测试守的是「换存储层不能动 HTTP 契约」：同一个 srv 换 SQLite 后端后，
// 排盘、详情、列表三条 PC 端主链路必须逐字段等价，且重启后盘面还在。

func decodeSQLiteData(t *testing.T, env testEnvelope, dst any) {
	t.Helper()
	if err := json.Unmarshal(env.Data, dst); err != nil {
		t.Fatalf("解析 data 失败: %v", err)
	}
}

func newSQLiteTestEnv(t *testing.T, dbPath string) *testEnv {
	t.Helper()
	seq := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08}
	r := bytes.NewReader(bytes.Repeat(seq, 64))
	src := entropy.NewSourceWithReader(bytes.Repeat([]byte{0x2a}, 32), r, func() time.Time { return testNow })
	st, err := store.NewSQLite(dbPath)
	if err != nil {
		t.Fatalf("打开 SQLite: %v", err)
	}
	srv := httptest.NewServer(New("0.1.0-test", st, src))
	t.Cleanup(func() {
		srv.Close()
		_ = st.Close()
	})
	return &testEnv{srv: srv, src: src}
}

const castBody = `{"mode":"manual","question":"这次考试能否通过","at":"2026-11-25T10:00:00+08:00","tz":"Asia/Shanghai","lines":["老阳","少阴","少阳","老阳","少阴","少阳"]}`

// TestSQLiteStoreServesCastAndGet 校验排盘与详情在 SQLite 后端下行为不变。
func TestSQLiteStoreServesCastAndGet(t *testing.T) {
	env := newSQLiteTestEnv(t, filepath.Join(t.TempDir(), "mingyun.db"))

	cast := doRequest(t, env, "POST", "/api/v1/charts/liuyao/cast", castBody, 200)
	var view struct {
		ChartID  string `json:"chart_id"`
		Method   string `json:"method"`
		Question string `json:"question"`
		Facts    []struct {
			Key   string `json:"key"`
			Label string `json:"label"`
		} `json:"facts"`
	}
	decodeSQLiteData(t, cast, &view)
	if view.ChartID == "" {
		t.Fatal("排盘未返回 chart_id")
	}
	if view.Method != "liuyao" {
		t.Fatalf("method = %q", view.Method)
	}
	if view.Question != "这次考试能否通过" {
		t.Fatalf("question 失真: %q", view.Question)
	}
	if len(view.Facts) == 0 {
		t.Fatal("排盘未返回 facts")
	}

	got := doRequest(t, env, "GET", "/api/v1/charts/"+view.ChartID, "", 200)
	var again struct {
		ChartID   string `json:"chart_id"`
		Question  string `json:"question"`
		CreatedAt string `json:"created_at"`
	}
	decodeSQLiteData(t, got, &again)
	if again.ChartID != view.ChartID {
		t.Fatalf("详情 chart_id = %q，期望 %q", again.ChartID, view.ChartID)
	}
	if again.Question != view.Question {
		t.Fatalf("详情 question 失真: %q", again.Question)
	}
	if again.CreatedAt == "" {
		t.Fatal("详情缺 created_at")
	}
}

// TestSQLiteStoreServersList 校验 /charts 列表的分页与过滤在 SQLite 后端下不变。
func TestSQLiteStoreServersList(t *testing.T) {
	env := newSQLiteTestEnv(t, filepath.Join(t.TempDir(), "mingyun.db"))

	for i := 0; i < 3; i++ {
		doRequest(t, env, "POST", "/api/v1/charts/liuyao/cast", castBody, 200)
	}

	list := doRequest(t, env, "GET", "/api/v1/charts?method=liuyao&limit=2", "", 200)
	var page struct {
		Items []struct {
			ChartID string `json:"chart_id"`
		} `json:"items"`
		Total int `json:"total"`
	}
	decodeSQLiteData(t, list, &page)
	if page.Total != 3 {
		t.Fatalf("total = %d，期望 3", page.Total)
	}
	if len(page.Items) != 2 {
		t.Fatalf("items = %d，期望 2（limit 生效）", len(page.Items))
	}

	// 其他术数过滤后应为空，证明 method 条件没被吞掉。
	other := doRequest(t, env, "GET", "/api/v1/charts?method=ziwei", "", 200)
	var otherPage struct {
		Items []struct{} `json:"items"`
		Total int        `json:"total"`
	}
	decodeSQLiteData(t, other, &otherPage)
	if otherPage.Total != 0 || len(otherPage.Items) != 0 {
		t.Fatalf("ziwei 过滤应无结果，实际 total=%d items=%d", otherPage.Total, len(otherPage.Items))
	}
}

// TestSQLiteStoreSurvivesRestart 用同一份 db 文件重建服务，模拟 api 进程重启。
func TestSQLiteStoreSurvivesRestart(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "mingyun.db")

	first := newSQLiteTestEnv(t, dbPath)
	cast := doRequest(t, first, "POST", "/api/v1/charts/liuyao/cast", castBody, 200)
	var view struct {
		ChartID string `json:"chart_id"`
	}
	decodeSQLiteData(t, cast, &view)

	second := newSQLiteTestEnv(t, dbPath)
	got := doRequest(t, second, "GET", "/api/v1/charts/"+view.ChartID, "", 200)
	var again struct {
		ChartID  string `json:"chart_id"`
		Question string `json:"question"`
	}
	decodeSQLiteData(t, got, &again)
	if again.ChartID != view.ChartID {
		t.Fatalf("重启后取不到盘面: %q", again.ChartID)
	}
	if again.Question != "这次考试能否通过" {
		t.Fatalf("重启后内容失真: %q", again.Question)
	}
}

// TestSQLiteStoreUnknownChartStill404 守住错误码：换存储后「盘面不存在」不变。
func TestSQLiteStoreUnknownChartStill404(t *testing.T) {
	env := newSQLiteTestEnv(t, filepath.Join(t.TempDir(), "mingyun.db"))
	doRequest(t, env, "GET", "/api/v1/charts/does-not-exist", "", 404)
}
