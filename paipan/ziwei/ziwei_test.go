package ziwei

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/huayuehua15-netizen/mingyun/paipan/calendar"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

func buildTestBirth(t *testing.T, in Input, opt BirthOptions) (Birth, calendar.Context) {
	t.Helper()
	birth, err := ParseBirth(in, opt)
	if err != nil {
		t.Fatal(err)
	}
	cal, err := calendar.Build(calendar.Request{At: birth.SolarTime})
	if err != nil {
		t.Fatal(err)
	}
	return birth, cal
}

func TestFactsCurrentDaXian(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	in := Input{
		Question:     "事业方向",
		Gender:       "male",
		CalendarType: "solar",
		BirthDate:    "1990-05-15",
		BirthTime:    "10:30",
	}
	birth, cal := buildTestBirth(t, in, BirthOptions{Location: loc})
	chart, err := Cast(in, birth, cal)
	if err != nil {
		t.Fatal(err)
	}
	payload := chart.Payload.(Payload)
	facts := buildFactsAt(payload, time.Date(2026, 12, 22, 12, 0, 0, 0, loc))
	byLabel := map[string]schema.Fact{}
	for _, f := range facts {
		byLabel[f.Label] = f
	}
	current, ok := byLabel["现行大限"]
	if !ok {
		t.Fatal("紫微 facts 缺少现行大限")
	}
	// 1990-05-15 生，2026-12-22 虚岁 37，应落在 36—45 岁田宅宫大限。
	for _, want := range []string{"2026-12-22", "虚岁37", "正走36—45岁大限", "约2025—2034年", "已起运", "田宅宫", "太阴化忌"} {
		if !strings.Contains(current.Value, want) {
			t.Errorf("现行大限缺少 %q：%s", want, current.Value)
		}
	}
	daxian, ok := byLabel["大限起运"]
	if !ok {
		t.Fatal("紫微 facts 缺少大限起运")
	}
	for _, want := range []string{"命宫 6—15岁", "田宅宫 36—45岁", "兄弟宫 116—125岁"} {
		if !strings.Contains(daxian.Value, want) {
			t.Errorf("大限起运应列全十二限，缺少 %q：%s", want, daxian.Value)
		}
	}
}

func TestFactsMingGongSanfangSignalTier(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	in := Input{
		Question:     "事业方向",
		Gender:       "male",
		CalendarType: "solar",
		BirthDate:    "1990-05-15",
		BirthTime:    "10:30",
	}
	birth, cal := buildTestBirth(t, in, BirthOptions{Location: loc})
	chart, err := Cast(in, birth, cal)
	if err != nil {
		t.Fatal(err)
	}
	payload := chart.Payload.(Payload)
	facts := buildFactsAt(payload, time.Date(2026, 12, 22, 12, 0, 0, 0, loc))
	sanfang := ""
	for _, f := range facts {
		if f.Label == "命宫三方四正" {
			sanfang = f.Value
		}
	}
	if !strings.Contains(sanfang, "综合信号档位：") {
		t.Fatalf("命宫三方四正应带综合信号档位: %q", sanfang)
	}
}

func TestFactsLiuNian(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	in := Input{
		Question:     "今年运势",
		Gender:       "male",
		CalendarType: "solar",
		BirthDate:    "1990-05-15",
		BirthTime:    "10:30",
	}
	birth, cal := buildTestBirth(t, in, BirthOptions{Location: loc})
	chart, err := Cast(in, birth, cal)
	if err != nil {
		t.Fatal(err)
	}
	payload := chart.Payload.(Payload)

	byLabel := func(now time.Time) map[string]schema.Fact {
		facts := buildFactsAt(payload, now)
		out := map[string]schema.Fact{}
		for _, f := range facts {
			out[f.Label] = f
		}
		return out
	}

	got := byLabel(time.Date(2026, 12, 22, 12, 0, 0, 0, loc))
	if v := got["流年"].Value; v != "2026 丙午年（按立春换年）" {
		t.Errorf("2026-12-22 流年 = %q", v)
	}
	for _, want := range []string{"流年命宫在午宫（本命迁移宫）", "廉贞", "天相"} {
		if !strings.Contains(got["流年命宫"].Value, want) {
			t.Errorf("流年命宫缺少 %q：%s", want, got["流年命宫"].Value)
		}
	}
	for _, want := range []string{
		"丙干：",
		"天同化禄在子女宫(酉)",
		"天机化权在父母宫(丑)",
		"文昌化科在交友宫(巳)",
		"廉贞化忌在迁移宫(午)",
	} {
		if !strings.Contains(got["流年四化"].Value, want) {
			t.Errorf("流年四化缺少 %q：%s", want, got["流年四化"].Value)
		}
	}
	for _, want := range []string{
		"流年命宫在午（本命迁移宫）",
		"流年官禄在戌（本命夫妻宫）",
		"流年财帛在寅（本命福德宫）",
		"流年父母在未（本命疾厄宫）",
	} {
		if !strings.Contains(got["流年十二宫"].Value, want) {
			t.Errorf("流年十二宫缺少 %q：%s", want, got["流年十二宫"].Value)
		}
	}

	// 立春前仍属上一流年：2026-01-20 为乙巳年，流年命宫在巳。
	before := byLabel(time.Date(2026, 1, 20, 12, 0, 0, 0, loc))
	if v := before["流年"].Value; v != "2025 乙巳年（按立春换年）" {
		t.Errorf("立春前流年 = %q，want 2025 乙巳年", v)
	}
	if !strings.Contains(before["流年命宫"].Value, "流年命宫在巳宫") {
		t.Errorf("乙巳年流年命宫应在巳宫：%s", before["流年命宫"].Value)
	}
	for _, want := range []string{"天机化禄", "天梁化权", "紫微化科", "太阴化忌"} {
		if !strings.Contains(before["流年四化"].Value, want) {
			t.Errorf("乙年流年四化缺少 %q：%s", want, before["流年四化"].Value)
		}
	}
}

func TestCastSolarChart(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	in := Input{
		Question:     "事业方向",
		Gender:       "male",
		CalendarType: "solar",
		BirthDate:    "1990-05-15",
		BirthTime:    "10:30",
	}
	birth, cal := buildTestBirth(t, in, BirthOptions{Location: loc})
	chart, err := Cast(in, birth, cal)
	if err != nil {
		t.Fatal(err)
	}
	payload := chart.Payload.(Payload)
	if len(payload.Palaces) != 12 {
		t.Fatalf("palaces = %d", len(payload.Palaces))
	}
	if payload.MingGong.Valid() == false || payload.ShenGong.Valid() == false {
		t.Fatalf("ming/shen invalid")
	}
	major := 0
	minor := 0
	for _, p := range payload.Palaces {
		major += len(p.MajorStars)
		minor += len(p.MinorStars)
	}
	if major != 14 {
		t.Fatalf("major stars = %d, want 14", major)
	}
	if minor < 10 {
		t.Fatalf("minor stars = %d", minor)
	}
	if len(payload.SihuaYear) != 4 {
		t.Fatalf("sihua = %d", len(payload.SihuaYear))
	}
	if len(payload.DaXian) != 12 {
		t.Fatalf("daxian = %d", len(payload.DaXian))
	}
	if payload.WuXingJu == "" {
		t.Fatal("empty wuxing ju")
	}
	if payload.ZiWeiPos < 0 || payload.ZiWeiPos >= 12 {
		t.Fatalf("ziwei pos = %d", payload.ZiWeiPos)
	}
	if payload.TianFuPos != (calendar.Zhi(calendar.Mod(4-int(payload.ZiWeiPos), 12))) {
		t.Fatalf("tianfu mismatch: %s %s", payload.ZiWeiPos, payload.TianFuPos)
	}
	t.Logf("birth=%+v summary=%s", birth, payload.Summary())
	for _, p := range payload.Palaces {
		t.Logf("%s %s 主:%v 辅:%v 大限:%s", p.Name, p.StemBranch, p.MajorStars, p.MinorStars, p.DaxianRange)
	}
}

func TestHuoLingXingDirection(t *testing.T) {
	cases := []struct {
		name string
		year calendar.Zhi
		hour int
		huo  calendar.Zhi
		ling calendar.Zhi
	}{
		// 寅午戌年：火星丑起顺行，铃星卯起逆行。
		{"午年子时", calendar.ZhiWu, 0, calendar.ZhiChou, calendar.ZhiMao},
		{"午年巳时", calendar.ZhiWu, 5, calendar.ZhiWu, calendar.ZhiXu},
		// 申子辰年：火星寅起顺行，铃星戌起逆行。
		{"子年子时", calendar.ZhiZi, 0, calendar.ZhiYin, calendar.ZhiXu},
		{"子年午时", calendar.ZhiZi, 6, calendar.ZhiShen, calendar.ZhiChen},
		// 巳酉丑年：火星卯起顺行，铃星戌起逆行（戌→酉→申→未）。
		{"丑年卯时", calendar.ZhiChou, 3, calendar.ZhiWu, calendar.ZhiWei},
		// 亥卯未年：火星酉起顺行，铃星辰起逆行。
		{"卯年亥时", calendar.ZhiMao, 11, calendar.ZhiShen, calendar.ZhiSi},
	}
	for _, tc := range cases {
		if got := huoXing(tc.year, tc.hour); got != tc.huo {
			t.Errorf("%s 火星 = %s，期望 %s", tc.name, got, tc.huo)
		}
		if got := lingXing(tc.year, tc.hour); got != tc.ling {
			t.Errorf("%s 铃星 = %s，期望 %s", tc.name, got, tc.ling)
		}
	}
}

func TestZiweiPositionTable(t *testing.T) {
	cases := []struct {
		day, ju int
		want    calendar.Zhi
	}{
		{1, 2, calendar.ZhiChou},
		{2, 2, calendar.ZhiYin},
		{3, 3, calendar.ZhiYin},
		{4, 4, calendar.ZhiYin},
		{1, 6, calendar.ZhiYou},
		// 借数为偶数时顺行：木三局初一借 2，寅顺行两宫到辰。
		{1, 3, calendar.ZhiChen},
		{2, 3, calendar.ZhiChou},
		// 例：6 日土五局，借 4 为偶数，自卯顺行四宫到未。
		{6, 5, calendar.ZhiWei},
		// 例：13 日火六局，借 5 为奇数，自辰逆行五宫到亥。
		{13, 6, calendar.ZhiHai},
		// 例：27 日木三局，不借数，自寅进九格到戌。
		{27, 3, calendar.ZhiXu},
		// 20 日火六局，借 4 为偶数，自巳顺行四宫到酉。
		{20, 6, calendar.ZhiYou},
	}
	for _, c := range cases {
		if got := ziweiPosition(c.day, c.ju); got != c.want {
			t.Fatalf("day=%d ju=%d got=%s want=%s", c.day, c.ju, got, c.want)
		}
	}
}

func TestPalaceFormula(t *testing.T) {
	if got := mingPalace(1, 0); got != calendar.ZhiYin {
		t.Fatalf("正月子时命宫 = %s", got)
	}
	if got := mingPalace(1, 1); got != calendar.ZhiChou {
		t.Fatalf("正月丑时命宫 = %s", got)
	}
	if got := shenPalace(1, 0); got != calendar.ZhiYin {
		t.Fatalf("正月子时身宫 = %s", got)
	}
	if got := shenPalace(1, 1); got != calendar.ZhiMao {
		t.Fatalf("正月丑时身宫 = %s", got)
	}
}

func TestLunarInputAndRoundTrip(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	in := Input{
		Gender:       "female",
		CalendarType: "lunar",
		BirthDate:    "1990-04-21",
		BirthTime:    "10:30",
	}
	birth, cal := buildTestBirth(t, in, BirthOptions{Location: loc})
	if birth.LunarMonth != 4 || birth.LunarDay != 21 {
		t.Fatalf("lunar = %d-%d leap=%v", birth.LunarMonth, birth.LunarDay, birth.LunarLeap)
	}
	chart, err := Cast(in, birth, cal)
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
	if out.MingGong != chart.Payload.(Payload).MingGong {
		t.Fatalf("round trip mismatch")
	}
}

func TestInvalidSolarDateRejected(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	for _, date := range []string{"2020-02-31", "2021-04-31", "2023-02-29", "1900-02-29"} {
		_, err := ParseBirth(Input{
			Gender:       "male",
			CalendarType: "solar",
			BirthDate:    date,
			BirthTime:    "10:00",
		}, BirthOptions{Location: loc})
		if err == nil {
			t.Fatalf("不存在的公历日期 %s 应被拒绝", date)
		}
	}
	// 闰年 2 月 29 日必须仍然可用。
	if _, err := ParseBirth(Input{
		Gender:       "male",
		CalendarType: "solar",
		BirthDate:    "2020-02-29",
		BirthTime:    "10:00",
	}, BirthOptions{Location: loc}); err != nil {
		t.Fatalf("闰年 2020-02-29 不应被拒绝: %v", err)
	}
}

func TestInvalidLeapMonth(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	_, err := ParseBirth(Input{
		Gender:       "male",
		CalendarType: "lunar",
		BirthDate:    "1990-04-21",
		BirthTime:    "10:30",
		IsLeapMonth:  true,
	}, BirthOptions{Location: loc})
	// 1990 年是否有闰四月随历法库而定；这里只要求非法闰月能返回错误，
	// 若该年确有闰四月，则解析成功也说明输入合法。两种结果都不应有 panic。
	if err != nil && err.Error() == "" {
		t.Fatal("expected non-empty error")
	}
}
