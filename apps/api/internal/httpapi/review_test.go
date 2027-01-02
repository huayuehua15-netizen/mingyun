package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/entropy"
	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/store"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

func newReviewEnv(t *testing.T, st store.ChartStore) *testEnv {
	t.Helper()
	src := entropy.NewSourceWithReader(bytes.Repeat([]byte{0x2a}, 32), bytes.NewReader(nil), func() time.Time { return testNow })
	srv := httptest.NewServer(New("0.1.0-test", st, src))
	t.Cleanup(srv.Close)
	return &testEnv{srv: srv, src: src}
}

func seedChart(t *testing.T, st store.ChartStore, id string) {
	t.Helper()
	rec := store.Record{
		ChartID:   id,
		Method:    schema.MethodLiuYao,
		Question:  "这次合作能不能成",
		Summary:   "乾为天",
		Chart:     schema.Chart{ChartID: id, Method: schema.MethodLiuYao},
		CreatedAt: testNow,
	}
	if err := st.Save(rec); err != nil {
		t.Fatalf("写入测试盘面: %v", err)
	}
}

func decodeReviewData(t *testing.T, env testEnvelope) (string, reviewView) {
	t.Helper()
	var data struct {
		ChartID string      `json:"chart_id"`
		Review  *reviewView `json:"review"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("解析响应: %v", err)
	}
	if data.Review == nil {
		t.Fatalf("响应缺少 review: %s", string(env.Data))
	}
	return data.ChartID, *data.Review
}

func TestSaveReviewPartialUpdate(t *testing.T) {
	st := store.NewMemory()
	seedChart(t, st, "chart-review-1")
	ts := newReviewEnv(t, st)

	env := doRequest(t, ts, http.MethodPatch, "/api/v1/charts/chart-review-1/review",
		`{"outcome":"hit","outcome_note":"三日后对方主动来电，合作谈成。"}`, http.StatusOK)
	id, rv := decodeReviewData(t, env)
	if id != "chart-review-1" || rv.Outcome != "hit" || !strings.Contains(rv.OutcomeNote, "合作谈成") {
		t.Fatalf("应验字段未保存: %+v", rv)
	}
	if rv.OutcomeAt == "" {
		t.Fatal("写入应验后应带 outcome_at")
	}

	// 只改批注：不应应清零 outcome / outcome_note。
	env = doRequest(t, ts, http.MethodPatch, "/api/v1/charts/chart-review-1/review",
		`{"notes":"事后看，世爻临月建是主线。"}`, http.StatusOK)
	_, rv = decodeReviewData(t, env)
	if rv.Notes == "" || rv.NotesAt == "" {
		t.Fatalf("批注未保存: %+v", rv)
	}
	if rv.Outcome != "hit" || rv.OutcomeNote == "" {
		t.Fatalf("只改批注不应动应验字段: %+v", rv)
	}

	// 清空应验：outcome 与 note 都置空后，outcome_at 一起清掉。
	env = doRequest(t, ts, http.MethodPatch, "/api/v1/charts/chart-review-1/review",
		`{"outcome":"","outcome_note":""}`, http.StatusOK)
	_, rv = decodeReviewData(t, env)
	if rv.Outcome != "" || rv.OutcomeNote != "" || rv.OutcomeAt != "" {
		t.Fatalf("应验应被清空: %+v", rv)
	}
}

func TestSaveReviewRejectsBadOutcome(t *testing.T) {
	st := store.NewMemory()
	seedChart(t, st, "chart-review-2")
	ts := newReviewEnv(t, st)

	env := doRequest(t, ts, http.MethodPatch, "/api/v1/charts/chart-review-2/review",
		`{"outcome":"maybe"}`, http.StatusBadRequest)
	if env.Code != 10001 {
		t.Fatalf("错误码应为 10001，实为 %d", env.Code)
	}

	env = doRequest(t, ts, http.MethodPatch, "/api/v1/charts/chart-review-2/review",
		`{"outcome_note":"`+strings.Repeat("长", 2001)+`"}`, http.StatusBadRequest)
	if env.Code != 10001 {
		t.Fatalf("超长复盘笔记应被拒绝，实为 %d", env.Code)
	}
}

func TestSaveReviewMissingChart(t *testing.T) {
	st := store.NewMemory()
	ts := newReviewEnv(t, st)
	doRequest(t, ts, http.MethodPatch, "/api/v1/charts/not-exist/review", `{"outcome":"hit"}`, http.StatusNotFound)
}

func TestGetChartIncludesReview(t *testing.T) {
	st := store.NewMemory()
	seedChart(t, st, "chart-review-3")
	ts := newReviewEnv(t, st)

	doRequest(t, ts, http.MethodPatch, "/api/v1/charts/chart-review-3/review", `{"outcome":"partial"}`, http.StatusOK)

	var got struct {
		ChartID string      `json:"chart_id"`
		Review  *reviewView `json:"review"`
	}
	env := doRequest(t, ts, http.MethodGet, "/api/v1/charts/chart-review-3", "", http.StatusOK)
	if err := json.Unmarshal(env.Data, &got); err != nil {
		t.Fatalf("解析盘面响应: %v", err)
	}
	if got.Review == nil || got.Review.Outcome != "partial" {
		t.Fatalf("盘面详情应带上复盘字段: %s", string(env.Data))
	}
}

func TestSQLiteReviewPersistsAcrossRestart(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "mingyun.db")
	st, err := store.NewSQLite(dbPath)
	if err != nil {
		t.Fatalf("打开 SQLite: %v", err)
	}
	seedChart(t, st, "chart-review-4")
	ts := newReviewEnv(t, st)
	doRequest(t, ts, http.MethodPatch, "/api/v1/charts/chart-review-4/review",
		`{"outcome":"miss","outcome_note":"未按预期发生。","notes":"世应俱空。"}`, http.StatusOK)
	_ = st.Close()

	// 重开同一个库：复盘字段应仍在（走 ALTER TABLE 迁移后的列）。
	st2, err := store.NewSQLite(dbPath)
	if err != nil {
		t.Fatalf("重新打开 SQLite: %v", err)
	}
	defer func() { _ = st2.Close() }()
	rec, ok := st2.Get("chart-review-4")
	if !ok {
		t.Fatal("重开库后应能读回盘面")
	}
	if rec.Outcome != "miss" || rec.OutcomeNote != "未按预期发生。" || rec.Notes != "世应俱空。" {
		t.Fatalf("复盘字段未持久化: %+v", rec)
	}
	if rec.OutcomeAt.IsZero() || rec.NotesAt.IsZero() {
		t.Fatalf("复盘时间戳未持久化: %+v", rec)
	}
}
