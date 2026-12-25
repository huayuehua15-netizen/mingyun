package qimen

import (
	"strings"
	"testing"
	"time"

	"github.com/huayuehua15-netizen/mingyun/paipan/calendar"
)

func buildCal(t *testing.T, at string) calendar.Context {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := time.ParseInLocation("2006-01-02 15:04", at, loc)
	if err != nil {
		t.Fatal(err)
	}
	cal, err := calendar.Build(calendar.Request{At: parsed, DayBoundary: calendar.ZiChu})
	if err != nil {
		t.Fatal(err)
	}
	return cal
}

func TestCastKnownChart(t *testing.T) {
	// 与公开排盘样例对照：2026-11-27 06:41，小雪下元，阴遁二局；
	// 旬首甲戌己，值符天蓬落坎一，值使休门落坤二，时空亡申酉，马星巳在巽四。
	cal := buildCal(t, "2026-11-27 06:41")
	chart, err := Cast(Input{Question: "这次比赛能否进入决赛？"}, cal)
	if err != nil {
		t.Fatalf("Cast: %v", err)
	}
	p := chart.Payload.(Payload)
	if p.Dun != "阴遁" || p.Ju != 2 || p.Yuan != "下元" || p.SolarTerm != "小雪" {
		t.Fatalf("起局 = %s%d局 %s %s", p.Dun, p.Ju, p.SolarTerm, p.Yuan)
	}
	if p.XunShou != "甲戌己" || p.ZhiFu != "天蓬" || p.ZhiFuPalace != 1 {
		t.Fatalf("旬首/值符 = %s %s@%d", p.XunShou, p.ZhiFu, p.ZhiFuPalace)
	}
	if p.ZhiShi != "休门" || p.ZhiShiPalace != 2 {
		t.Fatalf("值使 = %s@%d", p.ZhiShi, p.ZhiShiPalace)
	}
	if p.Kong[0].String() != "申" || p.Kong[1].String() != "酉" {
		t.Fatalf("时空亡 = %s%s", p.Kong[0], p.Kong[1])
	}
	if p.Horse.String() != "巳" || p.HorsePalace != 4 {
		t.Fatalf("马星 = %s@%d", p.Horse, p.HorsePalace)
	}
	if len(p.Palaces) != 9 {
		t.Fatalf("九宫数量 = %d", len(p.Palaces))
	}
	if p.Palaces[4].Door != "" || p.Palaces[4].God != "" {
		t.Fatalf("中五宫不应有门神: door=%q god=%q", p.Palaces[4].Door, p.Palaces[4].God)
	}
	if p.Palaces[4].Star != "天禽" || p.Palaces[0].Star != "天蓬" {
		t.Fatalf("九星落宫异常: 中=%s 坎=%s", p.Palaces[4].Star, p.Palaces[0].Star)
	}
	if p.Palaces[1].Door != "休门" {
		t.Fatalf("值使应临坤二，实际坤二 door=%q", p.Palaces[1].Door)
	}
	if p.Palaces[0].God != "值符" {
		t.Fatalf("值符神应临坎一，实际 %q", p.Palaces[0].God)
	}
}

func TestFactsExposeShiGanPalace(t *testing.T) {
	cal := buildCal(t, "2026-11-27 06:41")
	chart, err := Cast(Input{Question: "这次比赛能否进入决赛？"}, cal)
	if err != nil {
		t.Fatal(err)
	}
	p := chart.Payload.(Payload)
	found := ""
	for _, f := range chart.Facts {
		if f.Key == "qimen.shigan" {
			found = f.Value
		}
	}
	if found == "" {
		t.Fatal("缺少时干落宫事实")
	}
	targetStem := string([]rune(p.HourGZ)[0])
	if targetStem == "甲" {
		targetStem = p.Instrument
	}
	wantPalace := ""
	for _, palace := range p.Palaces {
		if palace.HeavenGan.String() == targetStem {
			wantPalace = palaceNames[palace.Index]
			break
		}
	}
	if wantPalace == "" || !strings.Contains(found, "时干"+targetStem) || !strings.Contains(found, wantPalace) {
		t.Fatalf("时干落宫事实异常: %q，期望时干%s在%s", found, targetStem, wantPalace)
	}
}

func TestShiGanPalaceCarriesSignalTier(t *testing.T) {
	cal := buildCal(t, "2026-11-27 06:41")
	chart, err := Cast(Input{Question: "这次比赛能否进入决赛？"}, cal)
	if err != nil {
		t.Fatal(err)
	}
	found := ""
	for _, f := range chart.Facts {
		if f.Key == "qimen.shigan" {
			found = f.Value
		}
	}
	if !strings.Contains(found, "综合信号档位：") {
		t.Fatalf("时干落宫事实应带综合信号档位: %q", found)
	}
}

func TestAllStarsAndDoorsPresent(t *testing.T) {
	cal := buildCal(t, "2026-11-27 06:41")
	chart, err := Cast(Input{}, cal)
	if err != nil {
		t.Fatal(err)
	}
	p := chart.Payload.(Payload)
	stars := map[string]bool{}
	doors := map[string]bool{}
	for _, palace := range p.Palaces {
		if palace.Star != "" {
			stars[palace.Star] = true
		}
		if palace.Door != "" {
			doors[palace.Door] = true
		}
	}
	for _, want := range []string{"天蓬", "天芮", "天冲", "天辅", "天禽", "天心", "天柱", "天任", "天英"} {
		if !stars[want] {
			t.Errorf("缺星: %s", want)
		}
	}
	for _, want := range []string{"休门", "生门", "伤门", "杜门", "景门", "死门", "惊门", "开门"} {
		if !doors[want] {
			t.Errorf("缺门: %s", want)
		}
	}
}

func TestYuanBoundary(t *testing.T) {
	// 符头地支分组：子午卯酉上元、寅申巳亥中元、辰戌丑未下元。
	cases := []struct {
		day  calendar.GanZhi
		want int
	}{
		{calendar.MustGanZhi(calendar.GanJia, calendar.ZhiZi), 0},
		{calendar.MustGanZhi(calendar.GanJi, calendar.ZhiMao), 0},
		{calendar.MustGanZhi(calendar.GanJia, calendar.ZhiYin), 1},
		{calendar.MustGanZhi(calendar.GanJi, calendar.ZhiWei), 2},
	}
	for _, c := range cases {
		got, err := yuanOf(c.day)
		if err != nil || got != c.want {
			t.Errorf("yuanOf(%s) = %d, %v; want %d", c.day, got, err, c.want)
		}
	}
}

func TestZhiFuCenterPalaceJiKun(t *testing.T) {
	// 2024-01-04 03:30 CST：冬至上元阳遁一局，丁卯日壬寅时，旬首甲午辛，
	// 值符天辅；时干壬在地盘中五宫，按“值符落中五寄坤二”应标在坤二宫，
	// 且天盘值符星与八神值符都应实际落在坤二，而不是中五。
	cal := buildCal(t, "2024-01-04 03:30")
	chart, err := Cast(Input{}, cal)
	if err != nil {
		t.Fatalf("Cast: %v", err)
	}
	p := chart.Payload.(Payload)
	if p.Dun != "阳遁" || p.Ju != 1 || p.Yuan != "上元" {
		t.Fatalf("起局 = %s%d局 %s, want 阳遁1局 上元", p.Dun, p.Ju, p.Yuan)
	}
	if p.ZhiFu != "天辅" || p.ZhiFuPalace != 2 {
		t.Fatalf("值符 = %s@%d, want 天辅@2", p.ZhiFu, p.ZhiFuPalace)
	}
	if !p.Palaces[1].IsZhiFu || p.Palaces[1].Star != "天辅" || p.Palaces[1].God != "值符" {
		t.Fatalf("坤二宫应标值符并临天辅/值符神: %+v", p.Palaces[1])
	}
	if p.Palaces[4].IsZhiFu || p.Palaces[4].Star != "天禽" || p.Palaces[4].God != "" {
		t.Fatalf("中五宫不应标值符或落八神: %+v", p.Palaces[4])
	}
	found := false
	for _, f := range chart.Facts {
		if f.Key == "qimen.zhifu" && f.Value == "天辅落坤二宫" {
			found = true
		}
	}
	if !found {
		t.Fatalf("fact qimen.zhifu 应为 天辅落坤二宫")
	}
	if p.School["qin"] != "ji_kun" {
		t.Fatalf("school.qin = %q", p.School["qin"])
	}
}
