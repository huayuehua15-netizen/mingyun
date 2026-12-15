package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// writeLegacyFile 按 File 存储的格式写一份旧版 charts.json。
func writeLegacyFile(t *testing.T, path string, records []Record) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	payload := filePayload{Version: 1, Records: records}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateFromFileImportsLegacyRecords(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "charts.json")
	writeLegacyFile(t, legacy, []Record{
		testRecord("old-1"),
		testRecord("old-2"),
		testRecord("old-3"),
	})

	st, err := NewSQLite(filepath.Join(dir, "mingyun.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	stats, err := MigrateFromFile(st, legacy)
	if err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	if stats.Total != 3 || stats.Imported != 3 || stats.Skipped != 0 {
		t.Fatalf("统计不符: %+v", stats)
	}
	if st.Len() != 3 {
		t.Fatalf("迁移后记录数 = %d，应为 3", st.Len())
	}

	// 盘面内容必须原样保留，否则前端详情页会缺字段。
	rec, ok := st.Get("old-2")
	if !ok {
		t.Fatal("old-2 未导入")
	}
	if rec.Question != "这次考试能否通过" || rec.Summary != "六爻 · 泽火革" {
		t.Fatalf("内容失真: question=%q summary=%q", rec.Question, rec.Summary)
	}
	if rec.Chart.ChartID != "old-2" {
		t.Fatalf("chart 载荷失真: chart_id=%q", rec.Chart.ChartID)
	}

	// 旧文件必须原地保留，方便回滚。
	if _, err := os.Stat(legacy); err != nil {
		t.Fatalf("旧文件被删除: %v", err)
	}
}

func TestMigrateFromFileIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "charts.json")
	writeLegacyFile(t, legacy, []Record{testRecord("dup-1"), testRecord("dup-2")})

	st, err := NewSQLite(filepath.Join(dir, "mingyun.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	if _, err := MigrateFromFile(st, legacy); err != nil {
		t.Fatal(err)
	}

	// 第二次启动再跑一遍：不应重复写入，也不应报错。
	stats, err := MigrateFromFile(st, legacy)
	if err != nil {
		t.Fatalf("重复迁移报错: %v", err)
	}
	if stats.Imported != 0 || stats.Skipped != 2 {
		t.Fatalf("重复迁移统计不符: %+v", stats)
	}
	if st.Len() != 2 {
		t.Fatalf("重复迁移后记录数 = %d，应为 2", st.Len())
	}
}

func TestMigrateFromFileMissingSourceIsNoop(t *testing.T) {
	dir := t.TempDir()
	st, err := NewSQLite(filepath.Join(dir, "mingyun.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	// 全新部署没有 charts.json，不能因此报错挡住启动。
	stats, err := MigrateFromFile(st, filepath.Join(dir, "charts.json"))
	if err != nil {
		t.Fatalf("缺少旧文件不应报错: %v", err)
	}
	if stats.Total != 0 || stats.Imported != 0 {
		t.Fatalf("统计应为空: %+v", stats)
	}
}

func TestMigrateFromFileKeepsExistingRowsUntouched(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "charts.json")
	writeLegacyFile(t, legacy, []Record{testRecord("shared")})

	st, err := NewSQLite(filepath.Join(dir, "mingyun.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	// 先放一条同 ID 但内容不同的记录，模拟「迁移前已在新库里落过盘」。
	fresh := testRecord("shared")
	fresh.Question = "新库里的版本"
	if err := st.Save(fresh); err != nil {
		t.Fatal(err)
	}

	stats, err := MigrateFromFile(st, legacy)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Imported != 0 || stats.Skipped != 1 {
		t.Fatalf("统计不符: %+v", stats)
	}
	rec, _ := st.Get("shared")
	if rec.Question != "新库里的版本" {
		t.Fatalf("迁移覆盖了已有记录: question=%q", rec.Question)
	}
}
