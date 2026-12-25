package httpapi

import (
	"path/filepath"
	"testing"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/store"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

// 这组测试在 httpapi 包里直接打 store 的导出方法，把缓存表与额度表的
// 读写行为固定下来。放在这里是因为它同时验证了「Server 拿到的
// ReadingCache / UsageStore 就是 SQLite 那一份实现」这层接线。

func newCacheStore(t *testing.T) *store.SQLite {
	t.Helper()
	st, err := store.NewSQLite(filepath.Join(t.TempDir(), "mingyun.db"))
	if err != nil {
		t.Fatalf("打开 SQLite: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestReadingCacheRoundTrip(t *testing.T) {
	st := newCacheStore(t)
	key := store.ReadingCacheKey("hash-1", "这次考试能否通过", "plain", "prompt-1", "model-a")
	if key == "" {
		t.Fatal("缓存键不应为空")
	}
	if _, ok := st.GetReading(key); ok {
		t.Fatal("空库里不应命中")
	}

	rec := store.Reading{
		CacheKey:      key,
		ChartID:       "chart-1",
		Method:        "liuyao",
		SnapshotHash:  "hash-1",
		Question:      "这次考试能否通过",
		Style:         "plain",
		PromptVersion: "prompt-1",
		Content:       "## 盘面要点\n就这么看。",
		Mode:          "ai",
		Model:         "model-a",
		Provider:      "custom",
		PromptTokens:  120,
		OutputTokens:  300,
	}
	if err := st.SaveReading(rec); err != nil {
		t.Fatalf("写入缓存: %v", err)
	}

	got, ok := st.GetReading(key)
	if !ok {
		t.Fatal("写入后应能读回")
	}
	if got.Content != rec.Content || got.Model != rec.Model || got.Provider != rec.Provider {
		t.Fatalf("缓存内容失真: %+v", got)
	}
	if got.SnapshotHash != "hash-1" || got.PromptVersion != "prompt-1" {
		t.Fatalf("缓存元信息失真: %+v", got)
	}
	if got.Hits != 0 {
		t.Fatalf("新写入的 hits 应为 0，实际 %d", got.Hits)
	}
}

func TestReadingCacheOverwriteAndBump(t *testing.T) {
	st := newCacheStore(t)
	key := "fixed-key"
	if err := st.SaveReading(store.Reading{CacheKey: key, Content: "第一版"}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveReading(store.Reading{CacheKey: key, Content: "第二版", Model: "m2"}); err != nil {
		t.Fatal(err)
	}

	got, ok := st.GetReading(key)
	if !ok {
		t.Fatal("应能读回")
	}
	if got.Content != "第二版" || got.Model != "m2" {
		t.Fatalf("同名键应覆盖: %+v", got)
	}

	for i := 0; i < 3; i++ {
		if err := st.BumpReadingHit(key); err != nil {
			t.Fatalf("第 %d 次累加: %v", i, err)
		}
	}
	got, _ = st.GetReading(key)
	if got.Hits != 3 {
		t.Fatalf("hits = %d，期望 3", got.Hits)
	}
}

func TestReadingCacheRejectsEmpty(t *testing.T) {
	st := newCacheStore(t)
	if err := st.SaveReading(store.Reading{Content: "无键"}); err == nil {
		t.Fatal("空缓存键应报错")
	}
	if err := st.SaveReading(store.Reading{CacheKey: "k"}); err == nil {
		t.Fatal("空正文应报错")
	}
}

func TestAddUsageCountsAndRefunds(t *testing.T) {
	st := newCacheStore(t)

	if n, err := st.AddUsage("2026-12-02", "ip:1", store.UsageInterpret, 1); err != nil || n != 1 {
		t.Fatalf("首次累加 = %d / %v，期望 1", n, err)
	}
	if n, err := st.AddUsage("2026-12-02", "ip:1", store.UsageInterpret, 1); err != nil || n != 2 {
		t.Fatalf("第二次累加 = %d / %v，期望 2", n, err)
	}
	// 退还不会减成负数。
	if n, err := st.AddUsage("2026-12-02", "ip:1", store.UsageInterpret, -5); err != nil || n != 0 {
		t.Fatalf("超退后 = %d / %v，期望 0", n, err)
	}
	// 不同主体 / 天 / 种类各自独立。
	if n, _ := st.AddUsage("2026-12-02", "ip:2", store.UsageInterpret, 1); n != 1 {
		t.Fatalf("另一主体 = %d，期望 1", n)
	}
	if n, _ := st.AddUsage("2026-12-03", "ip:1", store.UsageInterpret, 1); n != 1 {
		t.Fatalf("另一天 = %d，期望 1", n)
	}
	if n, _ := st.AddUsage("2026-12-02", "ip:1", store.UsageFollowup, 1); n != 1 {
		t.Fatalf("另一类 = %d，期望 1", n)
	}
}

func TestUsageReadAndZeroDelta(t *testing.T) {
	st := newCacheStore(t)
	if _, err := st.AddUsage("2026-12-02", "ip:1", store.UsageInterpret, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddUsage("2026-12-02", "ip:1", store.UsageFollowup, 3); err != nil {
		t.Fatal(err)
	}
	if n, err := st.AddUsage("2026-12-02", "ip:1", store.UsageInterpret, 0); err != nil || n != 2 {
		t.Fatalf("零增量读取 = %d / %v，期望 2", n, err)
	}
	if n, err := st.AddUsage("2026-12-02", "ip:none", store.UsageInterpret, 0); err != nil || n != 0 {
		t.Fatalf("未知主体 = %d / %v，期望 0", n, err)
	}
	got, err := st.Usage("2026-12-02", "ip:1")
	if err != nil {
		t.Fatal(err)
	}
	if got[store.UsageInterpret] != 2 || got[store.UsageFollowup] != 3 {
		t.Fatalf("用量汇总失真: %+v", got)
	}
}

func TestCacheSurvivesReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mingyun.db")
	key := "persist-key"

	st, err := store.NewSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SaveReading(store.Reading{CacheKey: key, Content: "跨进程正文", Model: "m"}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddUsage("2026-12-02", "ip:1", store.UsageInterpret, 2); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	again, err := store.NewSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = again.Close() }()

	got, ok := again.GetReading(key)
	if !ok || got.Content != "跨进程正文" {
		t.Fatalf("重启后缓存失真: ok=%v %+v", ok, got)
	}
	if n, err := again.AddUsage("2026-12-02", "ip:1", store.UsageInterpret, 1); err != nil || n != 3 {
		t.Fatalf("重启后累加 = %d / %v，期望 3", n, err)
	}
}

func TestReadingCacheKeyShape(t *testing.T) {
	base := store.ReadingCacheKey("h", "问题", "plain", "p1", "m1")
	if base == "" {
		t.Fatal("键不应为空")
	}
	cases := map[string]string{
		"换盘面":  store.ReadingCacheKey("h2", "问题", "plain", "p1", "m1"),
		"换问题":  store.ReadingCacheKey("h", "另一个问题", "plain", "p1", "m1"),
		"换风格":  store.ReadingCacheKey("h", "问题", "classic", "p1", "m1"),
		"换提示词": store.ReadingCacheKey("h", "问题", "plain", "p2", "m1"),
		"换模型":  store.ReadingCacheKey("h", "问题", "plain", "p1", "m2"),
	}
	for name, key := range cases {
		if key == base {
			t.Fatalf("%s 后缓存键应变化", name)
		}
	}
	if got := store.ReadingCacheKey("", "问题", "plain", "p1", "m1"); got != "" {
		t.Fatalf("无盘面指纹时应返回空键，实际 %q", got)
	}
}

func TestReadingCacheKeyNormalizesWhitespace(t *testing.T) {
	a := store.ReadingCacheKey("h", "这次考试  能否通过", "plain", "p1", "m1")
	b := store.ReadingCacheKey("h", " 这次考试 能否通过 ", "plain", "p1", "m1")
	if a != b {
		t.Fatal("空白差异不应产生不同缓存键")
	}
}

// TestServerSeesCacheAndUsage 校验 Server 的类型断言真的拿到了 SQLite 那份实现。
func TestReadingCacheKeyChangesAcrossZiWeiPeriods(t *testing.T) {
	chart := schema.Chart{
		Method: schema.MethodZiWei,
		Facts: []schema.Fact{
			{Label: "流年", Value: "2026 丙午年（按立春换年）"},
			{Label: "现行大限", Value: "当前日期2026-12-22（虚岁37）：正走36—45岁大限（约2025—2034年）（已起运），田宅宫"},
		},
	}
	k1 := readingCacheKeyFor("snap", "今年事业怎么样", "plain", "p1", "m1", chart)

	// 同一年、同一大限内，仅当前日期变化，不应导致缓存失效。
	chart.Facts[1].Value = "当前日期2026-12-23（虚岁37）：正走36—45岁大限（约2025—2034年）（已起运），田宅宫"
	if k2 := readingCacheKeyFor("snap", "今年事业怎么样", "plain", "p1", "m1", chart); k2 != k1 {
		t.Fatal("同一流年与大限内，仅日期抬头变化不应改变缓存键")
	}

	// 跨立春进入下一流年，流年事实变化，缓存键必须变化。
	chart.Facts[0].Value = "2027 丁未年（按立春换年）"
	if k3 := readingCacheKeyFor("snap", "今年事业怎么样", "plain", "p1", "m1", chart); k3 == k1 {
		t.Fatal("流年变化后缓存键应变化，避免回放旧年解读")
	}
}

func TestServerSeesCacheAndUsage(t *testing.T) {
	ts, st := newSQLiteSettingsTestEnv(t, "on")
	_ = ts
	cache, ok := interface{}(st).(store.ReadingCache)
	if !ok {
		t.Fatal("SQLite 应实现 ReadingCache")
	}
	usage, ok := interface{}(st).(store.UsageStore)
	if !ok {
		t.Fatal("SQLite 应实现 UsageStore")
	}
	if cache == nil || usage == nil {
		t.Fatal("接口实现不应为 nil")
	}
	// 内存存储不实现这两个接口，据此降级为「不缓存不限额」。
	if _, ok := interface{}(store.NewMemory()).(store.ReadingCache); ok {
		t.Fatal("Memory 不应实现 ReadingCache")
	}
	if _, ok := interface{}(store.NewMemory()).(store.UsageStore); ok {
		t.Fatal("Memory 不应实现 UsageStore")
	}
}
