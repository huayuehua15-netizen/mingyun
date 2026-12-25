package daliuren

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/huayuehua15-netizen/mingyun/paipan/calendar"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

func testCalendar(t *testing.T, at time.Time) calendar.Context {
	t.Helper()
	cal, err := calendar.Build(calendar.Request{At: at})
	if err != nil {
		t.Fatal(err)
	}
	return cal
}

func TestCastBasicInvariants(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	cal := testCalendar(t, time.Date(2026, 11, 25, 14, 32, 0, 0, loc))
	chart, err := Cast(Input{Question: "这次考试能否通过？"}, cal)
	if err != nil {
		t.Fatal(err)
	}
	if chart.Method != schema.MethodDaLiuRen {
		t.Fatalf("method = %q", chart.Method)
	}
	if err := chart.Validate(); err != nil {
		t.Fatal(err)
	}

	payload, ok := chart.Payload.(Payload)
	if !ok {
		t.Fatalf("payload type = %T", chart.Payload)
	}
	if len(payload.TianPan) != 12 {
		t.Fatalf("tianpan = %d", len(payload.TianPan))
	}
	seen := map[calendar.Zhi]bool{}
	for _, p := range payload.TianPan {
		if seen[p.Heaven] {
			t.Fatalf("天盘重复: %s", p.Heaven)
		}
		seen[p.Heaven] = true
	}
	if len(payload.SiKe) != 4 {
		t.Fatalf("sike = %d", len(payload.SiKe))
	}
	if len(payload.SanChuan) != 3 {
		t.Fatalf("sanchuan = %d", len(payload.SanChuan))
	}
	if payload.SanChuan[0].Branch == payload.SanChuan[1].Branch && payload.SanChuan[0].Branch == payload.SanChuan[2].Branch {
		t.Fatalf("三传不应三支全同: %+v", payload.SanChuan)
	}
	if payload.MonthGeneral.Zhi != cal.MonthGeneral.Zhi {
		t.Fatalf("月将 = %s, want %s", payload.MonthGeneral.Zhi, cal.MonthGeneral.Zhi)
	}
	if len(chart.Facts) < 8 {
		t.Fatalf("facts = %d", len(chart.Facts))
	}
}

func TestSanChuanCarriesSignalTier(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	cal := testCalendar(t, time.Date(2026, 11, 25, 14, 32, 0, 0, loc))
	chart, err := Cast(Input{Question: "这次考试能否通过？"}, cal)
	if err != nil {
		t.Fatal(err)
	}
	sanchuan := ""
	for _, f := range chart.Facts {
		if f.Label == "三传" {
			sanchuan = f.Value
		}
	}
	if !strings.Contains(sanchuan, "综合信号档位：") {
		t.Fatalf("三传事实应带综合信号档位: %q", sanchuan)
	}
}

func TestFuYinAndFanYin(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	fuyinCal := testCalendar(t, time.Date(2026, 11, 25, 3, 32, 0, 0, loc))
	fuyinChart, err := Cast(Input{}, fuyinCal)
	if err != nil {
		t.Fatal(err)
	}
	fuyin := fuyinChart.Payload.(Payload)
	if fuyin.Gate != "伏吟" {
		t.Fatalf("寅时 gate = %s, want 伏吟 (%s)", fuyin.Gate, fuyin.Summary())
	}

	// 申时（15:32）与月将寅相冲，为返吟。
	fanyinCal := testCalendar(t, time.Date(2026, 11, 25, 15, 32, 0, 0, loc))
	fanyinChart, err := Cast(Input{}, fanyinCal)
	if err != nil {
		t.Fatal(err)
	}
	fanyin := fanyinChart.Payload.(Payload)
	if fanyin.Gate != "返吟" && fanyin.Gate != "贼克" && fanyin.Gate != "比用" && fanyin.Gate != "涉害" {
		t.Fatalf("申时 gate = %s, want 返吟或贼克 (%s)", fanyin.Gate, fanyin.Summary())
	}

	// 纯规则层验证：返吟无克时取驿马，中传支上神、末传干上神，不被遥克截走。
	tian := buildTianPan(calendar.ZhiHai, calendar.ZhiSi)
	sike := buildSiKe(tian, calendar.GanXin, calendar.ZhiChou)
	gate, _, first, middle, last, err := buildSanChuan(tian, sike, calendar.GanXin, calendar.ZhiChou, calendar.ZhiSi, calendar.ZhiHai)
	if err != nil {
		t.Fatal(err)
	}
	if gate != "返吟" {
		t.Fatalf("返吟 gate = %s", gate)
	}
	if first != yiMa(calendar.ZhiChou) {
		t.Fatalf("返吟初传 = %s, want 驿马 %s", first, yiMa(calendar.ZhiChou))
	}
	if middle != calendar.ZhiWei || last != calendar.ZhiChen {
		t.Fatalf("辛丑日返吟无克中末传 = %s→%s, want 未→辰", middle, last)
	}
}

// TestSiKeFirstLessonUsesDayGan 第一课下神是日干本身而非寄宫支：
// 乙为木，辰为土，乙日第一课见辰应判下贼上。
func TestSiKeFirstLessonUsesDayGan(t *testing.T) {
	var id [12]calendar.Zhi
	for i := range id {
		id[i] = calendar.Zhi(i)
	}
	sike := buildSiKe(id, calendar.GanYi, calendar.ZhiWei)
	if sike[0].Lower != "乙" || sike[0].LowerWuXing != "木" || sike[0].Relation != "下贼上" {
		t.Fatalf("乙日伏吟第一课 = %+v，want 乙/木/下贼上", sike[0])
	}
}

// TestSanChuanClassicalCases 以《大六壬大全》《六壬金针》《六壬三传法详解》等
// 通行课例校验九宗门中末传与特殊取法。
func TestSanChuanClassicalCases(t *testing.T) {
	cases := []struct {
		name                            string
		general, hour                   calendar.Zhi
		dayGan                          calendar.Gan
		dayZhi                          calendar.Zhi
		wantGate, wantName              string
		wantFirst, wantMiddle, wantLast calendar.Zhi
	}{
		{"昴星阳日 辰将卯时戊申日", calendar.ZhiChen, calendar.ZhiMao, calendar.GanWu, calendar.ZhiShen, "昴星", "虎视", calendar.ZhiXu, calendar.ZhiYou, calendar.ZhiWu},
		{"昴星阴日 丑将辰时丁丑日", calendar.ZhiChou, calendar.ZhiChen, calendar.GanDing, calendar.ZhiChou, "昴星", "冬蛇掩目", calendar.ZhiZi, calendar.ZhiChen, calendar.ZhiXu},
		{"别责阳日 丑将子时戊午日", calendar.ZhiChou, calendar.ZhiZi, calendar.GanWu, calendar.ZhiWu, "别责", "别责课", calendar.ZhiYin, calendar.ZhiWu, calendar.ZhiWu},
		{"别责阳日 辰将卯时丙辰日", calendar.ZhiChen, calendar.ZhiMao, calendar.GanBing, calendar.ZhiChen, "别责", "别责课", calendar.ZhiHai, calendar.ZhiWu, calendar.ZhiWu},
		{"八专阳日 丑将辰时甲寅日", calendar.ZhiChou, calendar.ZhiChen, calendar.GanJia, calendar.ZhiYin, "八专", "八专课", calendar.ZhiChou, calendar.ZhiHai, calendar.ZhiHai},
		{"八专阴日 辰将丑时丁未日", calendar.ZhiChen, calendar.ZhiChou, calendar.GanDing, calendar.ZhiWei, "八专", "八专课", calendar.ZhiHai, calendar.ZhiXu, calendar.ZhiXu},
		{"伏吟有克 未将未时乙未日", calendar.ZhiWei, calendar.ZhiWei, calendar.GanYi, calendar.ZhiWei, "伏吟", "重审", calendar.ZhiChen, calendar.ZhiWei, calendar.ZhiChou},
		{"伏吟有克 丑将丑时癸丑日", calendar.ZhiChou, calendar.ZhiChou, calendar.GanGui, calendar.ZhiChou, "伏吟", "元首", calendar.ZhiChou, calendar.ZhiXu, calendar.ZhiWei},
		{"伏吟自刑 卯将卯时丁卯日", calendar.ZhiMao, calendar.ZhiMao, calendar.GanDing, calendar.ZhiMao, "伏吟", "自信", calendar.ZhiMao, calendar.ZhiZi, calendar.ZhiWu},
		{"伏吟自刑 辰将辰时壬辰日", calendar.ZhiChen, calendar.ZhiChen, calendar.GanRen, calendar.ZhiChen, "伏吟", "自任", calendar.ZhiHai, calendar.ZhiChen, calendar.ZhiXu},
		{"伏吟 子将子时壬子日", calendar.ZhiZi, calendar.ZhiZi, calendar.GanRen, calendar.ZhiZi, "伏吟", "自任", calendar.ZhiHai, calendar.ZhiZi, calendar.ZhiMao},
		{"伏吟 酉将酉时丁酉日", calendar.ZhiYou, calendar.ZhiYou, calendar.GanDing, calendar.ZhiYou, "伏吟", "自信", calendar.ZhiYou, calendar.ZhiWei, calendar.ZhiChou},
		{"返吟无克 亥将巳时辛丑日", calendar.ZhiHai, calendar.ZhiSi, calendar.GanXin, calendar.ZhiChou, "返吟", "无依", calendar.ZhiHai, calendar.ZhiWei, calendar.ZhiChen},
		{"返吟无克 亥将巳时丁未日", calendar.ZhiHai, calendar.ZhiSi, calendar.GanDing, calendar.ZhiWei, "返吟", "无依", calendar.ZhiSi, calendar.ZhiChou, calendar.ZhiChou},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tian := buildTianPan(tc.general, tc.hour)
			sike := buildSiKe(tian, tc.dayGan, tc.dayZhi)
			gate, name, first, middle, last, err := buildSanChuan(tian, sike, tc.dayGan, tc.dayZhi, tc.hour, tc.general)
			if err != nil {
				t.Fatal(err)
			}
			if gate != tc.wantGate || name != tc.wantName {
				t.Fatalf("课体 = %s/%s, want %s/%s", gate, name, tc.wantGate, tc.wantName)
			}
			if first != tc.wantFirst || middle != tc.wantMiddle || last != tc.wantLast {
				t.Fatalf("三传 = %s→%s→%s, want %s→%s→%s", first, middle, last, tc.wantFirst, tc.wantMiddle, tc.wantLast)
			}
		})
	}
}

// TestSheHaiTieUsesEarthPalace 涉害受克次数相同时，孟仲季看天盘上神所临的地盘宫位，
// 而不是上神自己的本宫。辰将子时：辰（上神）临子（仲）、申临辰（季），同为 2 克时取季上申。
func TestSheHaiTieUsesEarthPalace(t *testing.T) {
	tian := buildTianPan(calendar.ZhiChen, calendar.ZhiZi)
	candidates := []keCandidate{
		{index: 1, upper: calendar.ZhiChen, kind: "下贼上"},
		{index: 2, upper: calendar.ZhiShen, kind: "下贼上"},
	}
	if s1, s2 := sheHaiScore(tian, candidates[0].upper), sheHaiScore(tian, candidates[1].upper); s1 != s2 {
		t.Fatalf("前提不成立：辰/申涉害分 %d/%d 应相同", s1, s2)
	}
	gate, _, got := selectKe(tian, candidates, calendar.GanJia)
	if gate != "涉害" || got != calendar.ZhiShen {
		t.Fatalf("涉害平局取 = %s/%s，want 涉害/申", gate, got)
	}
}

func TestYingQiFactDayOffsets(t *testing.T) {
	payload := Payload{
		DayGan: calendar.GanGeng,
		DayZhi: calendar.ZhiWu,
		SanChuan: []Chuan{
			{Name: "初传", Branch: calendar.ZhiChen},
			{Name: "中传", Branch: calendar.ZhiYou},
			{Name: "末传", Branch: calendar.ZhiYin},
		},
		XunKong: [2]calendar.Zhi{calendar.ZhiXu, calendar.ZhiHai},
		ShenSha: []ShenSha{{Name: "驿马", Zhi: calendar.ZhiShen}},
	}
	fact, ok := yingQiFact(payload)
	if !ok {
		t.Fatal("庚午日有完整三传时应生成应期参考")
	}
	for _, want := range []string{
		"自日辰庚午起算",
		"初传辰（约10日后）",
		"中传酉（约3日后）",
		"末传寅（约8日后）",
		"旬空：戌（约4日后）、亥（约5日后）",
		"驿马：申（约2日后）",
	} {
		if !strings.Contains(fact.Value, want) {
			t.Errorf("应期参考缺少 %q：%s", want, fact.Value)
		}
	}
	if fact.Label != "应期参考" || fact.Weight != schema.WeightCore {
		t.Fatalf("应期参考事实元信息不符: %+v", fact)
	}
}

func TestYingQiFactSameDayOffset(t *testing.T) {
	payload := Payload{
		DayZhi: calendar.ZhiWu,
		SanChuan: []Chuan{
			{Name: "初传", Branch: calendar.ZhiWu},
		},
	}
	fact, ok := yingQiFact(payload)
	if !ok {
		t.Fatal("同日支应能生成应期参考")
	}
	if !strings.Contains(fact.Value, "午（当日，第0日）") {
		t.Fatalf("同日支应标为当日: %s", fact.Value)
	}
}

func TestBieZheYinDaySanHeDirection(t *testing.T) {
	var id [12]calendar.Zhi
	for i := range id {
		id[i] = calendar.Zhi(i)
	}
	for zhi, want := range map[calendar.Zhi]calendar.Zhi{
		calendar.ZhiYou:  calendar.ZhiChou,
		calendar.ZhiChou: calendar.ZhiSi,
		calendar.ZhiWei:  calendar.ZhiHai,
		calendar.ZhiHai:  calendar.ZhiMao,
	} {
		if got := bieZheFirst(id, nil, calendar.GanXin, zhi); got != want {
			t.Errorf("别责阴日 %s日 = %s, want %s", zhi, got, want)
		}
	}
}

func TestYaoKePrefersSameYinYang(t *testing.T) {
	// 庚（阳金）日，巳（阴火）先见、午（阳火）后见；两神克日取比日者午。
	sike := []SiKe{{Index: 1, Upper: calendar.ZhiSi}, {Index: 2, Upper: calendar.ZhiWu}}
	gate, name, got, ok := yaoKe(sike, calendar.GanGeng)
	if !ok || gate != "遥克" || name != "蒿矢" || got != calendar.ZhiWu {
		t.Fatalf("蒿矢两神克日 = %s/%s/%s ok=%v, want 遥克/蒿矢/午", gate, name, got, ok)
	}
	// 丙（阳火）日，酉（阴金）先见、申（阳金）后见；日克两神取比日者申。
	sike = []SiKe{{Index: 1, Upper: calendar.ZhiYou}, {Index: 2, Upper: calendar.ZhiShen}}
	gate, name, got, ok = yaoKe(sike, calendar.GanBing)
	if !ok || gate != "遥克" || name != "弹射" || got != calendar.ZhiShen {
		t.Fatalf("弹射日克两神 = %s/%s/%s ok=%v, want 遥克/弹射/申", gate, name, got, ok)
	}
}

func TestPayloadMarshalRoundTrip(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	cal := testCalendar(t, time.Date(2026, 11, 25, 14, 32, 0, 0, loc))
	chart, err := Cast(Input{}, cal)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(chart.Payload)
	if err != nil {
		t.Fatal(err)
	}
	var out Payload
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if out.SanChuan[0].Branch != chart.Payload.(Payload).SanChuan[0].Branch {
		t.Fatalf("round trip mismatch: %s", raw)
	}
}
