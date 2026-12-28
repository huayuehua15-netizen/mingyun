package bazi

import (
	"strings"
	"testing"
	"time"

	"github.com/huayuehua15-netizen/mingyun/paipan/calendar"
)

// TestFactsFullChain 断言服务端全量事实清单：档位行、起运、现行大运、
// 流年与近年干支表都必须存在且格式正确（API 视图只回 core，这层兜住 normal）。
func TestFactsFullChain(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	birth, err := ParseBirth(Input{Gender: "male", BirthDate: "1990-05-15", BirthTime: "10:30"},
		BirthOptions{Location: loc})
	if err != nil {
		t.Fatal(err)
	}
	cal, err := calendar.Build(calendar.Request{At: birth.SolarTime, DayBoundary: calendar.ZiChu})
	if err != nil {
		t.Fatal(err)
	}
	chart, err := Cast(Input{Question: "整体", Gender: "male", BirthDate: "1990-05-15", BirthTime: "10:30"}, birth, cal)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 12, 26, 12, 0, 0, 0, loc)
	facts := buildFacts(chart.Payload.(Payload), now)
	byLabel := map[string]string{}
	for _, f := range facts {
		byLabel[f.Label] = f.Value
	}

	for _, label := range []string{
		"四柱", "日主", "年柱", "月柱", "日柱", "时柱", "五行分布", "日主强弱",
		"格局", "用神参考", "胎元命宫身宫", "起运", "大运", "现行大运", "流年", "近年干支表",
	} {
		if byLabel[label] == "" {
			t.Errorf("事实缺少「%s」", label)
		}
	}

	if !strings.Contains(byLabel["日主强弱"], "综合信号档位：") {
		t.Errorf("日主强弱应含综合信号档位：%s", byLabel["日主强弱"])
	}
	// 1990-05-15 庚午·辛巳·庚辰（10:30 巳时，五鼠遁庚日起丙子→辛巳）。
	if !strings.Contains(byLabel["四柱"], "日柱庚辰") || !strings.Contains(byLabel["四柱"], "月柱辛巳") {
		t.Errorf("四柱异常：%s", byLabel["四柱"])
	}
	// 现行大运的干支必须出现在大运总表里（同一张运表，口径自洽）。
	cur := byLabel["现行大运"]
	_, step, ok := strings.Cut(cur, "正走第")
	if !ok {
		t.Fatalf("现行大运格式异常：%s", cur)
	}
	_, gzPart, ok := strings.Cut(step, "步")
	if !ok || len([]rune(gzPart)) < 2 {
		t.Fatalf("现行大运缺干支：%s", cur)
	}
	gz := string([]rune(gzPart)[:2])
	if !strings.Contains(byLabel["大运"], gz) {
		t.Errorf("现行大运 %s 不在大运总表：%s", gz, byLabel["大运"])
	}
	if !strings.Contains(cur, "截至2026年") {
		t.Errorf("现行大运应带查询年份口径：%s", cur)
	}
	// 2026 年为丙午年（立春后）。
	if !strings.Contains(byLabel["流年"], "丙午") {
		t.Errorf("流年应为丙午：%s", byLabel["流年"])
	}
	if !strings.Contains(byLabel["近年干支表"], "2026丙午") || !strings.Contains(byLabel["近年干支表"], "2028戊申") {
		t.Errorf("近年干支表异常：%s", byLabel["近年干支表"])
	}
	// 庚日主：丙=七杀、午本气丁=正官。
	if !strings.Contains(byLabel["流年"], "流年干丙对于日主为七杀") {
		t.Errorf("流年十神推算异常：%s", byLabel["流年"])
	}
}

// TestLateZiUsesOriginalMomentForYun 晚子时：日柱按 ZiChu 归次日，
// 但起运折数必须按原始出生时刻数到交节（与库 sect=2 一致的锚点）。
func TestLateZiUsesOriginalMomentForYun(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	birth, err := ParseBirth(Input{Gender: "male", BirthDate: "1975-12-31", BirthTime: "23:30"},
		BirthOptions{Location: loc})
	if err != nil {
		t.Fatal(err)
	}
	if !birth.LateZi {
		t.Fatal("应标记晚子时")
	}
	if birth.SolarTime.Day() != 31 {
		t.Fatalf("起运锚点应为原始时刻 31 日，实为 %d 日", birth.SolarTime.Day())
	}
	cal, err := calendar.Build(calendar.Request{At: birth.SolarTime, DayBoundary: calendar.ZiChu})
	if err != nil {
		t.Fatal(err)
	}
	chart, err := Cast(Input{Question: "整体", Gender: "male", BirthDate: "1975-12-31", BirthTime: "23:30"}, birth, cal)
	if err != nil {
		t.Fatal(err)
	}
	p := chart.Payload.(Payload)
	if p.Pillars[2].GanZhi != "壬子" {
		t.Errorf("晚子时日柱应归次日壬子，实为 %s", p.Pillars[2].GanZhi)
	}
	if p.QiYun.StartYear != 1983 {
		t.Errorf("起运年应按原始时刻折算，实为 %d", p.QiYun.StartYear)
	}
}
