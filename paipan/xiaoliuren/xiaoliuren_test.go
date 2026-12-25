package xiaoliuren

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

func TestCastLunarNewYear(t *testing.T) {
	// 2024-02-10 为农历正月初一。月=1、日=1、子时=0，
	// 最终 (1+1+0-3) mod 6 = 0，落大安。
	cal := buildCal(t, "2024-02-10 00:30")
	chart, err := Cast(Input{Question: "这次考试能否通过？"}, cal)
	if err != nil {
		t.Fatalf("Cast: %v", err)
	}
	p := chart.Payload.(Payload)
	if p.LunarMonth != 1 || p.LunarDay != 1 {
		t.Fatalf("农历日期错误: %d月%d日", p.LunarMonth, p.LunarDay)
	}
	if p.FinalPalace.Name != "大安" {
		t.Fatalf("落宫 = %s，想要大安", p.FinalPalace.Name)
	}
}

func TestCastHourMovesPalace(t *testing.T) {
	// 同一天巳时（时支序数 6），(1+1+6-3) mod 6 = 5，落空亡。
	cal := buildCal(t, "2024-02-10 10:30")
	chart, err := Cast(Input{}, cal)
	if err != nil {
		t.Fatalf("Cast: %v", err)
	}
	p := chart.Payload.(Payload)
	if p.FinalPalace.Name != "空亡" {
		t.Fatalf("落宫 = %s，想要空亡", p.FinalPalace.Name)
	}
	if len(chart.Facts) < 6 {
		t.Fatalf("facts 过少: %d", len(chart.Facts))
	}
}

func TestFactsExposeMonthDayAndMeaning(t *testing.T) {
	cal := buildCal(t, "2024-02-10 10:30")
	chart, err := Cast(Input{}, cal)
	if err != nil {
		t.Fatal(err)
	}
	p := chart.Payload.(Payload)
	got := map[string]string{}
	for _, f := range chart.Facts {
		got[f.Label] = f.Value
	}
	if !strings.Contains(got["月宫"], p.MonthPalace.Name) || !strings.Contains(got["日宫"], p.DayPalace.Name) {
		t.Fatalf("月宫/日宫事实缺少属性: 月=%q 日=%q", got["月宫"], got["日宫"])
	}
	if !strings.Contains(got["落宫"], p.FinalPalace.Meaning) {
		t.Fatalf("落宫事实缺少释义: %q", got["落宫"])
	}
}

func TestThreePalacesDiffer(t *testing.T) {
	cal := buildCal(t, "2024-02-10 10:30")
	chart, err := Cast(Input{}, cal)
	if err != nil {
		t.Fatal(err)
	}
	p := chart.Payload.(Payload)
	if p.MonthPalace.Name != "大安" || p.DayPalace.Name != "大安" {
		t.Fatalf("月日宫应从大安起: 月%s 日%s", p.MonthPalace.Name, p.DayPalace.Name)
	}
	if len(p.SixPalaces) != 6 {
		t.Fatalf("六宫数量 = %d", len(p.SixPalaces))
	}
}

func TestFactsExposeSignalTier(t *testing.T) {
	// 月大安（吉）、日大安（吉）、时空亡（凶）：+2 吉 -1 凶 = 落在中/强档。
	cal := buildCal(t, "2024-02-10 10:30")
	chart, err := Cast(Input{}, cal)
	if err != nil {
		t.Fatal(err)
	}
	var luogong string
	for _, f := range chart.Facts {
		if f.Label == "落宫" {
			luogong = f.Value
		}
	}
	if !strings.Contains(luogong, "综合信号档位：") {
		t.Fatalf("落宫事实应带综合信号档位: %q", luogong)
	}
}
