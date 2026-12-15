package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/store"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

// 这组测试守三件事：
//   1. 同一张盘 + 同一个问题 + 同一个模型只调一次模型，第二次命中缓存；
//   2. 命中缓存不扣额度；
//   3. 额度用完挡在入口，生成失败会退还。

// newQuotaEnv 用环境变量配好额度上限后建 SQLite 环境。
// 传 0 表示该类不限额，也与「没配额度」等价。
func newQuotaEnv(t *testing.T, interpret, followup int) (*testEnv, *store.SQLite) {
	t.Helper()
	t.Setenv("MINGYUN_DAILY_INTERPRET", envInt(interpret))
	t.Setenv("MINGYUN_DAILY_FOLLOWUP", envInt(followup))
	return newSQLiteSettingsTestEnv(t, "on")
}

func envInt(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprint(n)
}

// configureModel 把主线路指向假上游。
func configureModel(t *testing.T, ts *testEnv, up *httptest.Server, model string) {
	t.Helper()
	doRequest(t, ts, http.MethodPut, "/api/v1/settings/ai",
		fmt.Sprintf(`{"provider_id":"custom","base_url":%q,"model":%q,"api_key":"k"}`, up.URL+"/v1", model), http.StatusOK)
}

// TestInterpretCachedSecondCall 校验第二次相同解读命中缓存：
// 上游只被调用一次，第二次 meta 带 cached 标记，正文与首次一致。
func TestInterpretCachedSecondCall(t *testing.T) {
	ts, _ := newQuotaEnv(t, 0, 0)
	var hits int32
	upstream := fakeModelUpstream(t, http.StatusOK, fakeReading, &hits)
	configureModel(t, ts, upstream, "primary-model")

	chartID := castTestChartID(t, ts)
	body := `{"question":"这次考试能否通过","style":"plain"}`

	first := postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", body)
	_, firstText, errEvent, done := sseText(t, first)
	if errEvent != nil || !done || firstText != fakeReading {
		t.Fatalf("首次解读应成功: err=%v done=%v text=%q", errEvent, done, firstText)
	}

	second := postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", body)
	metas, secondText, errEvent, done := sseText(t, second)
	if errEvent != nil || !done {
		t.Fatalf("缓存回放应成功: err=%v done=%v", errEvent, done)
	}
	if secondText != firstText {
		t.Fatalf("缓存正文与首次不一致: %q vs %q", secondText, firstText)
	}
	if len(metas) == 0 || !metas[len(metas)-1].Cached {
		t.Fatalf("第二次 meta 应标记 cached: %+v", metas)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("上游调用次数 = %d，期望 1（第二次应命中缓存）", got)
	}
}

// TestInterpretCacheMissOnDifferentQuestion 校验问题不同就不命中缓存。
func TestInterpretCacheMissOnDifferentQuestion(t *testing.T) {
	ts, _ := newQuotaEnv(t, 0, 0)
	var hits int32
	upstream := fakeModelUpstream(t, http.StatusOK, fakeReading, &hits)
	configureModel(t, ts, upstream, "primary-model")

	chartID := castTestChartID(t, ts)
	postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过"}`)
	postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次面试能否通过"}`)

	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Fatalf("上游调用次数 = %d，期望 2（问题不同不应命中缓存）", got)
	}
}

// TestInterpretCacheMissOnDifferentModel 校验换模型后旧缓存失效。
func TestInterpretCacheMissOnDifferentModel(t *testing.T) {
	ts, _ := newQuotaEnv(t, 0, 0)
	upstreamA := fakeModelUpstream(t, http.StatusOK, fakeReading, nil)

	chartID := castTestChartID(t, ts)
	configureModel(t, ts, upstreamA, "model-a")
	postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过"}`)

	var hits int32
	upstreamB := fakeModelUpstream(t, http.StatusOK, fakeReading, &hits)
	configureModel(t, ts, upstreamB, "model-b")
	postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过"}`)

	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("换模型后上游调用次数 = %d，期望 1（旧缓存不应命中）", got)
	}
}

// TestInterpretCacheMissOnDifferentChart 校验换一副卦不会命中另一副卦的缓存。
func TestInterpretCacheMissOnDifferentChart(t *testing.T) {
	ts, _ := newQuotaEnv(t, 0, 0)
	var hits int32
	upstream := fakeModelUpstream(t, http.StatusOK, fakeReading, &hits)
	configureModel(t, ts, upstream, "primary-model")

	first := castTestChartID(t, ts)
	// 换一副卦：爻不同，指纹必然不同。
	body := `{"mode":"manual","question":"这次考试能否通过","at":"2026-11-25T14:30:00+08:00","lines":["少阴","少阳","少阳","少阴","少阳","少阴"]}`
	env := doRequest(t, ts, http.MethodPost, "/api/v1/charts/liuyao/cast", body, http.StatusOK)
	var view chartView
	if err := json.Unmarshal(env.Data, &view); err != nil {
		t.Fatal(err)
	}
	second := view.ChartID
	if first == second {
		t.Fatal("两次排盘应得到不同 chart_id")
	}

	postSSE(t, ts, "/api/v1/charts/"+first+"/interpret", `{"question":"这次考试能否通过"}`)
	postSSE(t, ts, "/api/v1/charts/"+second+"/interpret", `{"question":"这次考试能否通过"}`)

	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Fatalf("上游调用次数 = %d，期望 2（不同盘面不应共享缓存）", got)
	}
}

// TestInterpretCacheSharedByIdenticalCharts 校验内容完全相同的两张盘共享缓存。
//
// 同一时刻、同一爻象排两次，盘面内容一模一样，解读自然也应当一样；
// 这时候复用先前的结果是有意的去重，而不是错误命中。
func TestInterpretCacheSharedByIdenticalCharts(t *testing.T) {
	ts, _ := newQuotaEnv(t, 0, 0)
	var hits int32
	upstream := fakeModelUpstream(t, http.StatusOK, fakeReading, &hits)
	configureModel(t, ts, upstream, "primary-model")

	first := castTestChartID(t, ts)
	second := castTestChartID(t, ts)
	if first == second {
		t.Fatal("两次排盘应得到不同 chart_id")
	}

	postSSE(t, ts, "/api/v1/charts/"+first+"/interpret", `{"question":"这次考试能否通过"}`)
	events := postSSE(t, ts, "/api/v1/charts/"+second+"/interpret", `{"question":"这次考试能否通过"}`)
	metas, text, errEvent, done := sseText(t, events)
	if errEvent != nil || !done || text != fakeReading {
		t.Fatalf("同内容盘面应复用缓存: err=%v done=%v text=%q", errEvent, done, text)
	}
	if len(metas) == 0 || !metas[len(metas)-1].Cached {
		t.Fatalf("第二张盘的 meta 应标记 cached: %+v", metas)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("上游调用次数 = %d，期望 1", got)
	}
}

// TestInterpretQuotaExceeded 校验额度用完时返回 403 + 10201，且不再调用模型。
func TestInterpretQuotaExceeded(t *testing.T) {
	ts, _ := newQuotaEnv(t, 1, 0)
	var hits int32
	upstream := fakeModelUpstream(t, http.StatusOK, fakeReading, &hits)
	configureModel(t, ts, upstream, "primary-model")

	chartID := castTestChartID(t, ts)
	postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"第一次提问"}`)

	// 同一个问题再问会命中缓存、不扣额度，所以要换一个问题才构成超额。
	env := doRequest(t, ts, http.MethodPost, "/api/v1/charts/"+chartID+"/interpret",
		`{"question":"第二次提问"}`, http.StatusForbidden)
	if env.Code != 10201 {
		t.Fatalf("code = %d，期望 10201", env.Code)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("超额后不应再调模型，实际调用 %d 次", got)
	}
}

// TestInterpretQuotaNotConsumedByCache 校验命中缓存不扣额度：
// 上限 1 时，同一问题读两次都应该成功。
func TestInterpretQuotaNotConsumedByCache(t *testing.T) {
	ts, _ := newQuotaEnv(t, 1, 0)
	var hits int32
	upstream := fakeModelUpstream(t, http.StatusOK, fakeReading, &hits)
	configureModel(t, ts, upstream, "primary-model")

	chartID := castTestChartID(t, ts)
	body := `{"question":"这次考试能否通过"}`
	postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", body)
	postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", body)

	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("上游调用次数 = %d，期望 1", got)
	}
}

// TestInterpretQuotaRefundedOnFailure 校验生成失败会退还额度。
func TestInterpretQuotaRefundedOnFailure(t *testing.T) {
	ts, _ := newQuotaEnv(t, 1, 0)
	bad := fakeModelUpstream(t, http.StatusUnauthorized, "", nil)
	configureModel(t, ts, bad, "bad-model")

	chartID := castTestChartID(t, ts)
	events := postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过"}`)
	if _, _, errEvent, _ := sseText(t, events); errEvent == nil {
		t.Fatal("上游鉴权失败时应返回 error 事件")
	}

	good := fakeModelUpstream(t, http.StatusOK, fakeReading, nil)
	configureModel(t, ts, good, "good-model")
	events = postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过"}`)
	_, text, errEvent, done := sseText(t, events)
	if errEvent != nil || !done || text != fakeReading {
		t.Fatalf("失败后应退还额度，第二次解读应成功: err=%v done=%v text=%q", errEvent, done, text)
	}
}

// TestFollowupQuotaIndependent 校验追问额度与解读额度分开计数。
func TestFollowupQuotaIndependent(t *testing.T) {
	ts, _ := newQuotaEnv(t, 0, 1)
	readingUpstream := fakeModelUpstream(t, http.StatusOK, fakeReading, nil)
	followupUpstream := fakeModelUpstream(t, http.StatusOK, fakeFollowup, nil)

	chartID := castTestChartID(t, ts)
	configureModel(t, ts, readingUpstream, "reading-model")
	postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret", `{"question":"这次考试能否通过"}`)

	configureModel(t, ts, followupUpstream, "followup-model")
	postSSE(t, ts, "/api/v1/charts/"+chartID+"/messages", `{"message":"近期应注意什么"}`)

	env := doRequest(t, ts, http.MethodPost, "/api/v1/charts/"+chartID+"/messages",
		`{"message":"还有别的吗"}`, http.StatusForbidden)
	if env.Code != 10201 {
		t.Fatalf("code = %d，期望 10201", env.Code)
	}
}

// TestQuotaDisabledByDefault 校验没配额度时不限额。
func TestQuotaDisabledByDefault(t *testing.T) {
	ts, _ := newQuotaEnv(t, 0, 0)
	upstream := fakeModelUpstream(t, http.StatusOK, fakeReading, nil)
	configureModel(t, ts, upstream, "primary-model")

	chartID := castTestChartID(t, ts)
	for i := 0; i < 3; i++ {
		events := postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret",
			fmt.Sprintf(`{"question":"第 %d 个问题"}`, i))
		if _, _, errEvent, _ := sseText(t, events); errEvent != nil {
			t.Fatalf("不限额时第 %d 次应成功: %v", i, errEvent)
		}
	}
}

// TestMemoryStoreHasNoCacheOrQuota 守住降级路径：
// 内存存储没有缓存表也没有额度表，解读应照常进行（走离线摘要）。
func TestMemoryStoreHasNoCacheOrQuota(t *testing.T) {
	t.Setenv("MINGYUN_DAILY_INTERPRET", "1")
	ts := newTestEnv(t)

	chartID := castTestChartID(t, ts)
	for i := 0; i < 3; i++ {
		events := postSSE(t, ts, "/api/v1/charts/"+chartID+"/interpret",
			fmt.Sprintf(`{"question":"第 %d 个问题"}`, i))
		if _, _, errEvent, _ := sseText(t, events); errEvent != nil {
			t.Fatalf("内存存储第 %d 次应走离线摘要: %v", i, errEvent)
		}
	}
}

// TestSnapshotHashStable 校验同一副卦的指纹稳定，且不受 chart_id 与时间影响。
func TestSnapshotHashStable(t *testing.T) {
	chart := schema.Chart{
		Method:        schema.MethodLiuYao,
		EngineVersion: "0.1.0",
		School:        map[string]string{"liuyao": "default"},
		Payload:       map[string]any{"gua_name": "乾为天"},
	}
	h1 := store.SnapshotHash(chart)
	if h1 == "" {
		t.Fatal("指纹不应为空")
	}

	chart.ChartID = "another-id"
	chart.CreatedAt = testNow
	if h2 := store.SnapshotHash(chart); h2 != h1 {
		t.Fatalf("指纹应忽略 chart_id 与 created_at: %s vs %s", h1, h2)
	}

	// 换一副卦必须换一个指纹。
	chart.Payload = map[string]any{"gua_name": "坤为地"}
	if store.SnapshotHash(chart) == h1 {
		t.Fatal("payload 变化后指纹应变化")
	}
}

// TestSnapshotHashMethodSensitive 校验术数不同、payload 相同时指纹仍不同。
func TestSnapshotHashMethodSensitive(t *testing.T) {
	chart := schema.Chart{Method: schema.MethodLiuYao, EngineVersion: "0.1.0", Payload: map[string]any{"a": 1}}
	h1 := store.SnapshotHash(chart)
	chart.Method = schema.MethodQiMen
	if store.SnapshotHash(chart) == h1 {
		t.Fatal("术数不同时指纹应不同")
	}
}

// TestSnapshotHashPersisted 校验排盘时算出的指纹真的写进了库，
// 否则缓存键永远是空串，缓存功能等于没开。
//
// 同时守一条容易踩的坑：入参是强类型结构体时算出的指纹，必须与从库里
// 读回来（payload 已是 map[string]any）后重算的指纹一致，否则缓存永远不命中。
func TestSnapshotHashPersisted(t *testing.T) {
	ts, st := newQuotaEnv(t, 0, 0)
	chartID := castTestChartID(t, ts)

	rec, ok := st.Get(chartID)
	if !ok {
		t.Fatalf("盘面 %s 未落库", chartID)
	}
	if rec.SnapshotHash == "" {
		t.Fatal("Record.SnapshotHash 未写入")
	}
	if want := store.SnapshotHash(rec.Chart); want != rec.SnapshotHash {
		t.Fatalf("落库指纹 %q 与读回后重算 %q 不一致", rec.SnapshotHash, want)
	}
}
