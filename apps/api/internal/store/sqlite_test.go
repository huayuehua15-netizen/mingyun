package store

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/entropy"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

func newTestSQLite(t *testing.T) *SQLite {
	t.Helper()
	path := filepath.Join(t.TempDir(), "nested", "mingyun.db")
	st, err := NewSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestSQLitePersistsAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "mingyun.db")

	st, err := NewSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Save(testRecord("c1")); err != nil {
		t.Fatal(err)
	}
	if err := st.Save(testRecord("c2")); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := NewSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reopened.Close() }()

	if reopened.Len() != 2 {
		t.Fatalf("reload len = %d", reopened.Len())
	}
	rec, ok := reopened.Get("c1")
	if !ok || rec.Question != "这次考试能否通过" {
		t.Fatalf("reload c1 = %+v, ok=%v", rec, ok)
	}
	if rec.Method != schema.MethodLiuYao {
		t.Fatalf("method = %q", rec.Method)
	}
	if rec.Chart.ChartID != "c1" {
		t.Fatalf("chart payload chart_id = %q", rec.Chart.ChartID)
	}
	if len(rec.Chart.Facts) != 1 || rec.Chart.Facts[0].Value != "泽火革" {
		t.Fatalf("facts 丢失: %+v", rec.Chart.Facts)
	}
	if !rec.CreatedAt.Equal(testRecord("c1").CreatedAt) {
		t.Fatalf("created_at = %v", rec.CreatedAt)
	}

	list, total := reopened.List(ListOptions{Limit: 10})
	if total != 2 || len(list) != 2 {
		t.Fatalf("list total=%d len=%d", total, len(list))
	}
	if list[0].ChartID != "c2" {
		t.Fatalf("列表应按新到旧，首条 = %s", list[0].ChartID)
	}
}

func TestSQLiteSaveDuplicate(t *testing.T) {
	st := newTestSQLite(t)
	r := rec("a", schema.MethodLiuYao, time.Now())
	if err := st.Save(r); err != nil {
		t.Fatal(err)
	}
	if err := st.Save(r); err == nil {
		t.Fatal("重复 chart_id 应当报错")
	}
	if err := st.Save(rec("", schema.MethodLiuYao, time.Now())); err == nil {
		t.Fatal("空 chart_id 应当报错")
	}
	if st.Len() != 1 {
		t.Fatalf("Len = %d，重复写入不应产生新行", st.Len())
	}
}

func TestSQLiteList(t *testing.T) {
	st := newTestSQLite(t)
	base := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	if err := st.Save(rec("a", schema.MethodLiuYao, base)); err != nil {
		t.Fatal(err)
	}
	if err := st.Save(rec("b", schema.MethodLiuYao, base.Add(time.Minute))); err != nil {
		t.Fatal(err)
	}
	if err := st.Save(rec("c", schema.MethodDaLiuRen, base.Add(2*time.Minute))); err != nil {
		t.Fatal(err)
	}

	got, total := st.List(ListOptions{Limit: 2})
	if total != 3 || len(got) != 2 {
		t.Fatalf("total=%d len=%d", total, len(got))
	}
	if got[0].ChartID != "c" || got[1].ChartID != "b" {
		t.Fatalf("应按创建时间倒序: %v", []string{got[0].ChartID, got[1].ChartID})
	}

	got, total = st.List(ListOptions{Method: "liuyao", Limit: 10})
	if total != 2 || len(got) != 2 {
		t.Fatalf("按术数过滤 total=%d len=%d", total, len(got))
	}

	got, total = st.List(ListOptions{Offset: 1, Limit: 10})
	if total != 3 || len(got) != 2 || got[0].ChartID != "b" {
		t.Fatalf("游标偏移结果不符: total=%d len=%d first=%s", total, len(got), got[0].ChartID)
	}

	got, total = st.List(ListOptions{Offset: 1})
	if total != 3 || len(got) != 2 || got[0].ChartID != "b" {
		t.Fatalf("无 limit 时偏移结果不符: total=%d len=%d", total, len(got))
	}

	if _, ok := st.Get("missing"); ok {
		t.Fatal("不存在的记录不应命中")
	}
}

// TestSQLiteKeepsEntropy 确认熵源凭证能完整往返，前端复核摇卦依赖它。
func TestSQLiteKeepsEntropy(t *testing.T) {
	st := newTestSQLite(t)
	r := testRecord("e1")
	r.Entropy = &entropy.Toss{
		ID:        "abc123",
		Backs:     [6]int{3, 2, 1, 0, 3, 1},
		Proof:     "deadbeef",
		Source:    "crypto/rand",
		CreatedAt: time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC),
	}
	if err := st.Save(r); err != nil {
		t.Fatal(err)
	}
	got, ok := st.Get("e1")
	if !ok || got.Entropy == nil {
		t.Fatal("熵源未持久化")
	}
	if got.Entropy.BacksString() != "3,2,1,0,3,1" || got.Entropy.Proof != "deadbeef" {
		t.Fatalf("熵源往返不符: %+v", got.Entropy)
	}
}

// TestSQLiteConcurrentSave 是文件存储做不到的事：并发写入不会互相覆盖，
// 也不该出现 database is locked。
func TestSQLiteConcurrentSave(t *testing.T) {
	st := newTestSQLite(t)

	const n = 32
	var wg sync.WaitGroup
	errCh := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("concurrent-%02d", i)
			if err := st.Save(rec(id, schema.MethodQiMen, time.Now().Add(time.Duration(i)*time.Millisecond))); err != nil {
				errCh <- err
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("并发写入失败: %v", err)
	}
	if got := st.Len(); got != n {
		t.Fatalf("并发写入后 Len = %d，期望 %d", got, n)
	}
}
