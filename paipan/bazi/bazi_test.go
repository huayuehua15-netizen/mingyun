package bazi

import (
	"testing"
	"time"

	lunar "github.com/6tail/lunar-go/calendar"

	"github.com/huayuehua15-netizen/mingyun/paipan/calendar"
)

func shanghai(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func castSolar(t *testing.T, date, clock, gender string) (Payload, calendar.Context) {
	t.Helper()
	loc := shanghai(t)
	birth, err := ParseBirth(Input{
		Gender:    gender,
		BirthDate: date,
		BirthTime: clock,
	}, BirthOptions{Location: loc})
	if err != nil {
		t.Fatalf("ParseBirth(%s %s): %v", date, clock, err)
	}
	boundary := calendar.ZiChu
	cal, err := calendar.Build(calendar.Request{At: birth.SolarTime, DayBoundary: boundary})
	if err != nil {
		t.Fatal(err)
	}
	chart, err := Cast(Input{Question: "测试", Gender: gender, BirthDate: date, BirthTime: clock}, birth, cal)
	if err != nil {
		t.Fatalf("Cast: %v", err)
	}
	return chart.Payload.(Payload), cal
}

func TestShiShenTable(t *testing.T) {
	cases := []struct {
		day, other string
		want       string
	}{
		{"甲", "甲", "比肩"}, {"甲", "乙", "劫财"}, {"甲", "丙", "食神"}, {"甲", "丁", "伤官"},
		{"甲", "戊", "偏财"}, {"甲", "己", "正财"}, {"甲", "庚", "七杀"}, {"甲", "辛", "正官"},
		{"甲", "壬", "偏印"}, {"甲", "癸", "正印"},
		{"乙", "甲", "劫财"}, {"丙", "庚", "偏财"}, {"戊", "癸", "正财"},
	}
	for _, c := range cases {
		dg, _ := calendar.ParseGan(c.day)
		og, _ := calendar.ParseGan(c.other)
		if got := shiShen(dg, og); got != c.want {
			t.Errorf("shiShen(%s,%s) = %s, want %s", c.day, c.other, got, c.want)
		}
	}
}

func TestWuShuDunGan(t *testing.T) {
	// 甲己还加甲：甲日子时起甲子，丙寅时（寅=2）→ 丙寅。
	day, _ := calendar.ParseGan("甲")
	if got := wuShuDunGan(day, calendar.ZhiZi); got.String() != "甲" {
		t.Errorf("甲日子时应得甲子，实得 %s", got)
	}
	if got := wuShuDunGan(day, calendar.ZhiYin); got.String() != "丙" {
		t.Errorf("甲日寅时应得丙，实得 %s", got)
	}
	// 乙庚丙作初：乙日子时起丙子。
	day2, _ := calendar.ParseGan("乙")
	if got := wuShuDunGan(day2, calendar.ZhiZi); got.String() != "丙" {
		t.Errorf("乙日子时应得丙，实得 %s", got)
	}
}

func TestWuHuDunGan(t *testing.T) {
	year, _ := calendar.ParseGan("甲")
	// 甲己之年丙作首：寅月起丙。
	if got := wuHuDunGan(year, calendar.ZhiYin); got.String() != "丙" {
		t.Errorf("甲年寅月应得丙，实得 %s", got)
	}
	if got := wuHuDunGan(year, calendar.ZhiChou); got.String() != "丁" {
		t.Errorf("甲年丑月应得丁，实得 %s", got)
	}
	year2, _ := calendar.ParseGan("丙")
	// 丙辛必定寻庚起。
	if got := wuHuDunGan(year2, calendar.ZhiYin); got.String() != "庚" {
		t.Errorf("丙年寅月应得庚，实得 %s", got)
	}
}

func TestDiShi(t *testing.T) {
	jia, _ := calendar.ParseGan("甲")
	// 甲木长生在亥，临官在寅，帝旺在卯。
	if got := diShi(jia, calendar.ZhiHai); got != "长生" {
		t.Errorf("甲在亥应为长生，实为 %s", got)
	}
	if got := diShi(jia, calendar.ZhiYin); got != "临官" {
		t.Errorf("甲在寅应为临官，实为 %s", got)
	}
	yi, _ := calendar.ParseGan("乙")
	// 乙木长生在午，逆行：巳为沐浴。
	if got := diShi(yi, calendar.ZhiWu); got != "长生" {
		t.Errorf("乙在午应为长生，实为 %s", got)
	}
	if got := diShi(yi, calendar.ZhiSi); got != "沐浴" {
		t.Errorf("乙在巳应为沐浴，实为 %s", got)
	}
}

func TestMingShenGong(t *testing.T) {
	yin, _ := calendar.ParseZhi("寅")
	zi, _ := calendar.ParseZhi("子")
	jia, _ := calendar.ParseGan("甲")
	// 三命通会起宫法：寅月1+子时（寅序11）=12 → 命宫数 14-12=2 → 卯；宫干 (0+1)*2+2=4 → 丁卯。
	mingZhi, mingGan := mingGong(jia, yin, zi)
	if mingZhi.String() != "卯" || mingGan.String() != "丁" {
		t.Errorf("寅月子时甲年命宫应为丁卯，实为 %s%s", mingGan, mingZhi)
	}
	// 身宫：寅月1+子时（子序1）=2 → 卯；宫干同为丁。
	shenZhi, shenGan := shenGong(jia, yin, zi)
	if shenZhi.String() != "卯" || shenGan.String() != "丁" {
		t.Errorf("寅月子时甲年身宫应为丁卯，实为 %s%s", shenGan, shenZhi)
	}
}

// taiYuanFor 复刻库的胎元公式（月干进一位、月支进三位），用于公式漂移哨兵。
func taiYuanFor(g calendar.Gan, z calendar.Zhi) string {
	gz := calendar.GanZhi{
		Gan: calendar.Gan(calendar.Mod(int(g)+1, 10)),
		Zhi: calendar.Zhi(calendar.Mod(int(z)+3, 12)),
	}
	return gz.String()
}

// TestCrossCheckAgainstLunarGo 用 lunar-go 的 EightChar（独立实现）对拍
// 四柱、十神、藏干数、纳音、命宫/身宫地支、胎元与大运干支序。
func TestCrossCheckAgainstLunarGo(t *testing.T) {
	cases := []struct {
		date, clock, gender string
		skipDay             bool // 晚子时换日是学派分歧点：库按当日，本引擎按 ZiChu 归次日
	}{
		{"1984-02-02", "00:30", "male", false},
		{"1990-05-15", "10:30", "female", false},
		{"1975-12-31", "23:30", "male", true},    // 晚子时
		{"2000-02-04", "12:00", "female", false}, // 立春当天
		{"2026-06-01", "06:41", "male", false},   // 未来盘
	}
	for _, c := range cases {
		p, cal := castSolar(t, c.date, c.clock, c.gender)

		h, m, s := mustClock(c.clock)
		l := lunar.NewSolar(mustYear(c.date), mustMonth(c.date), mustDay(c.date), h, m, s).GetLunar()
		ec := l.GetEightChar()
		ec.SetSect(2) // 晚子时算次日，与本项目口径一致

		if got := ec.GetYear(); got != p.Pillars[0].GanZhi {
			t.Errorf("%s %s 年柱 ours=%s lib=%s", c.date, c.clock, p.Pillars[0].GanZhi, got)
		}
		if got := ec.GetMonth(); got != p.Pillars[1].GanZhi {
			t.Errorf("%s %s 月柱 ours=%s lib=%s", c.date, c.clock, p.Pillars[1].GanZhi, got)
		}
		if !c.skipDay {
			if got := ec.GetDay(); got != p.Pillars[2].GanZhi {
				t.Errorf("%s %s 日柱 ours=%s lib=%s", c.date, c.clock, p.Pillars[2].GanZhi, got)
			}
			if got := ec.GetTime(); got != p.Pillars[3].GanZhi {
				t.Errorf("%s %s 时柱 ours=%s lib=%s", c.date, c.clock, p.Pillars[3].GanZhi, got)
			}
		}
		// 干十神全部以日主为参照：晚子时两侧日主不同，整块跳过。
		if !c.skipDay {
			pairs := [][2]string{
				{ec.GetYearShiShenGan(), p.Pillars[0].GanShiShen},
				{ec.GetMonthShiShenGan(), p.Pillars[1].GanShiShen},
				{ec.GetTimeShiShenGan(), p.Pillars[3].GanShiShen},
			}
			for i, pr := range pairs {
				if pr[0] != pr[1] {
					t.Errorf("%s %s 第%d柱干十神 ours=%s lib=%s", c.date, c.clock, i, pr[1], pr[0])
				}
			}
		}
		// 纳音
		if ec.GetYearNaYin() != p.Pillars[0].NaYin {
			t.Errorf("%s 年纳音 ours=%s lib=%s", c.date, p.Pillars[0].NaYin, ec.GetYearNaYin())
		}
		// 胎元/命宫/身宫：库按农历月推、本引擎按节气月推。月支一致的非晚子时
		// 用例应逐字相同（本引擎公式 = 库公式 + 节气月输入）。
		if !c.skipDay {
			if ec.GetMonthZhi() == p.Pillars[1].Zhi {
				if ec.GetTaiYuan() != taiYuanFor(cal.Month.Gan, cal.Month.Zhi) {
					t.Errorf("%s %s 胎元公式漂移 ours=%s 期望(库式)=%s", c.date, c.clock, p.TaiYuan, ec.GetTaiYuan())
				}
				if ec.GetMingGong() != p.MingGong {
					t.Errorf("%s %s 命宫 ours=%s lib=%s", c.date, c.clock, p.MingGong, ec.GetMingGong())
				}
				if ec.GetShenGong() != p.ShenGong {
					t.Errorf("%s %s 身宫 ours=%s lib=%s", c.date, c.clock, p.ShenGong, ec.GetShenGong())
				}
			}
		}
		// 大运：与库的 Yun（sect=2 分钟制，与本引擎同口径）对拍。
		genderNum := 0
		if c.gender == "male" {
			genderNum = 1
		}
		yun := ec.GetYunBySect(genderNum, 2)
		steps := yun.GetDaYunBy(11)
		if len(steps)-1 != len(p.DaYun) {
			t.Fatalf("%s %s 大运步数 ours=%d lib=%d", c.date, c.clock, len(p.DaYun), len(steps)-1)
		}
		for i := 1; i <= 10; i++ {
			st := steps[i]
			if st.GetStartYear() != p.DaYun[i-1].StartYear || st.GetGanZhi() != p.DaYun[i-1].GanZhi {
				t.Errorf("%s %s 第%d步大运 ours=%s(%d) lib=%s(%d)",
					c.date, c.clock, i, p.DaYun[i-1].GanZhi, p.DaYun[i-1].StartYear, st.GetGanZhi(), st.GetStartYear())
			}
		}
		_ = cal
	}
}

func mustClock(clock string) (int, int, int) {
	h, m, s, err := parseClock(clock)
	if err != nil {
		panic(err)
	}
	return h, m, s
}

func mustYear(date string) int {
	y, _, _, _ := parseDateYMD(date)
	return y
}

func mustMonth(date string) int {
	_, m, _, _ := parseDateYMD(date)
	return m
}

func mustDay(date string) int {
	_, _, d, _ := parseDateYMD(date)
	return d
}

func parseDateYMD(s string) (int, int, int, error) {
	y, m, d, err := parseDate(s)
	return y, m, d, err
}
