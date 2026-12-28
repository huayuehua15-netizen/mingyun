package bazi

import (
	"fmt"
	"strings"
	"time"

	"github.com/huayuehua15-netizen/mingyun/paipan/calendar"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

// BuildFacts 是 buildFacts 的导出入口，供 API 从盘面快照重建事实清单。
func BuildFacts(p Payload) []schema.Fact {
	return buildFacts(p, time.Now())
}

// dayGan 解析日主天干。Cast 保证可解析。
func (p Payload) dayGan() calendar.Gan {
	g, err := calendar.ParseGan(p.DayMaster)
	if err != nil {
		return calendar.GanJia
	}
	return g
}

// buildFacts 把八字盘压成模型唯一可引用的事实清单。
func buildFacts(p Payload, now time.Time) []schema.Fact {
	day := p.dayGan()
	facts := []schema.Fact{}

	var four []string
	for _, pl := range p.Pillars {
		four = append(four, pl.Label+pl.GanZhi)
	}
	facts = append(facts, schema.Fact{
		Key: "bazi.pillars", Label: "四柱",
		Value:  strings.Join(four, " · "),
		Anchor: "/payload/pillars", Weight: schema.WeightCore,
	})
	facts = append(facts, schema.Fact{
		Key: "bazi.day_master", Label: "日主",
		Value:  fmt.Sprintf("%s（日干，五行属%s，%s干）", p.DayMaster, p.DayMasterWuXing, day.YinYang()),
		Anchor: "/payload/day_master", Weight: schema.WeightCore,
	})

	for i, pl := range p.Pillars {
		var cgs []string
		for _, cg := range pl.CangGan {
			cgs = append(cgs, fmt.Sprintf("%s%s（%s·%s）", cg.Gan, cg.WuXing, cg.ShiShen, cg.Tier))
		}
		ganLabel := pl.GanShiShen
		if i == 2 {
			ganLabel = "日主"
		}
		facts = append(facts, schema.Fact{
			Key:   fmt.Sprintf("bazi.pillar.%d", i),
			Label: pl.Label,
			Value: fmt.Sprintf("%s｜干十神%s｜支本气十神%s｜藏干%s｜纳音%s｜长生状态%s",
				pl.GanZhi, ganLabel, pl.ZhiShiShen, strings.Join(cgs, "、"), pl.NaYin, pl.DiShi),
			Anchor: fmt.Sprintf("/payload/pillars/%d", i), Weight: schema.WeightCore,
		})
	}

	wxOrder := []string{"木", "火", "土", "金", "水"}
	var wxParts []string
	for _, w := range wxOrder {
		wxParts = append(wxParts, fmt.Sprintf("%s%d", w, p.WuXingCount[w]))
	}
	facts = append(facts, schema.Fact{
		Key: "bazi.wuxing", Label: "五行分布",
		Value:  strings.Join(wxParts, " ") + "（按四天干与四地支本气统计，藏干明细见各柱行）",
		Weight: schema.WeightCore,
	})

	facts = append(facts, schema.Fact{
		Key: "bazi.strength", Label: "日主强弱",
		Value: fmt.Sprintf("综合信号档位：%s（得令%v、通根%d处、干帮%d处，粗算分%+d）。依据：%s。"+
			"档位为扶抑粗算口径，断语把握按档位校准；出现从格候选标注时不得把它直接当结论引用，需说明流派分歧。",
			p.Strength.Tier, p.Strength.DeLing, p.Strength.DeDi, p.Strength.DeShi, p.Strength.Score,
			strings.Join(p.Strength.Basis, "；")),
		Anchor: "/payload/strength", Weight: schema.WeightCore,
	})

	facts = append(facts, schema.Fact{
		Key: "bazi.geju", Label: "格局",
		Value:  p.GeJu.Name + "——" + p.GeJu.Basis,
		Anchor: "/payload/ge_ju", Weight: schema.WeightCore,
	})

	yong := "扶抑喜用：" + strings.Join(p.YongShen.Fuyi, "、")
	if p.YongShen.Tiaohou != "" {
		yong += "；" + p.YongShen.Tiaohou
	}
	yong += "。取法：" + p.YongShen.Method
	facts = append(facts, schema.Fact{
		Key: "bazi.yongshen", Label: "用神参考",
		Value:  yong,
		Anchor: "/payload/yong_shen", Weight: schema.WeightCore,
	})

	facts = append(facts, schema.Fact{
		Key: "bazi.gong", Label: "胎元命宫身宫",
		Value:  fmt.Sprintf("胎元%s · 命宫%s · 身宫%s", p.TaiYuan, p.MingGong, p.ShenGong),
		Weight: schema.WeightNormal,
	})

	if len(p.ShenSha) > 0 {
		var ss []string
		for _, s := range p.ShenSha {
			ss = append(ss, fmt.Sprintf("%s在%s（%s柱·%s）", s.Name, s.Zhi, s.Pil, s.Kind))
		}
		facts = append(facts, schema.Fact{
			Key: "bazi.shensha", Label: "神煞",
			Value:  strings.Join(ss, "、") + "（查法：日支三合局配驿马桃花华盖、日干配天乙文昌羊刃，年支并参）",
			Anchor: "/payload/shen_sha", Weight: schema.WeightNormal,
		})
	}

	yearYang := strings.ContainsAny("甲丙戊庚壬", string([]rune(p.Pillars[0].Gan)[0]))
	dir := "逆行"
	if p.QiYun.Forward {
		dir = "顺行"
	}
	facts = append(facts, schema.Fact{
		Key: "bazi.qiyun", Label: "起运",
		Value: fmt.Sprintf("%s年%s命，大运%s，数至%s，%s，虚岁%d、约%d年交运。",
			map[bool]string{true: "阳", false: "阴"}[yearYang],
			p.Gender, dir, p.QiYun.BaseTerm, p.QiYun.Days, p.QiYun.StartAge, p.QiYun.StartYear),
		Anchor: "/payload/qi_yun", Weight: schema.WeightCore,
	})

	var dyParts []string
	currentIdx := 0
	nowYear := now.Year()
	for _, d := range p.DaYun {
		dyParts = append(dyParts, fmt.Sprintf("%d—%d岁%s（%d—%d，干%s、支本气%s）",
			d.StartAge, d.StartAge+9, d.GanZhi, d.StartYear, d.EndYear, d.GanShiShen, d.ZhiShiShen))
		if nowYear >= d.StartYear && nowYear <= d.EndYear {
			currentIdx = d.Index
		}
	}
	facts = append(facts, schema.Fact{
		Key: "bazi.dayun", Label: "大运",
		Value:  strings.Join(dyParts, " → "),
		Anchor: "/payload/da_yun", Weight: schema.WeightCore,
	})
	if currentIdx > 0 && currentIdx <= len(p.DaYun) {
		d := p.DaYun[currentIdx-1]
		facts = append(facts, schema.Fact{
			Key: "bazi.dayun.current", Label: "现行大运",
			Value: fmt.Sprintf("截至%s年正走第%d步%s（%d—%d年），运干十神%s、运支本气十神%s、日主于运支%s；未到出运年份前按整段论，不得写成已换运",
				now.Format("2006"), d.Index, d.GanZhi, d.StartYear, d.EndYear, d.GanShiShen, d.ZhiShiShen, d.DiShi),
			Anchor: "/payload/da_yun", Weight: schema.WeightCore,
		})
	} else {
		facts = append(facts, schema.Fact{
			Key: "bazi.dayun.current", Label: "现行大运",
			Value:  fmt.Sprintf("尚未起运（虚岁%d交运），当下仍受月令格局主导，断当下阶段须写明这一口径", p.QiYun.StartAge),
			Anchor: "/payload/da_yun", Weight: schema.WeightCore,
		})
	}

	// 流年：以立春为界确定查询年的干支。
	if ln, err := calendar.YearPillar(now); err == nil {
		primary := cangGanTable[ln.Zhi][0].gan
		pilNames := [4]string{"年支", "月支", "日支", "时支"}
		rel := []string{
			fmt.Sprintf("流年干%s对于日主为%s", ln.Gan, shiShen(day, ln.Gan)),
			fmt.Sprintf("流年支%s本气%s对于日主为%s", ln.Zhi, primary, shiShen(day, primary)),
		}
		for i, pl := range p.Pillars {
			z, zErr := calendar.ParseZhi(pl.Zhi)
			if zErr != nil {
				continue
			}
			switch {
			case calendar.ZhiChong(ln.Zhi, z):
				rel = append(rel, fmt.Sprintf("流年支%s冲原局%s%s", ln.Zhi, pilNames[i], pl.Zhi))
			case calendar.ZhiLiuHe(ln.Zhi, z):
				rel = append(rel, fmt.Sprintf("流年支%s六合原局%s%s", ln.Zhi, pilNames[i], pl.Zhi))
			case ln.Zhi == z:
				rel = append(rel, fmt.Sprintf("流年支%s伏吟原局%s%s", ln.Zhi, pilNames[i], pl.Zhi))
			}
			g, gErr := calendar.ParseGan(pl.Gan)
			if gErr == nil && abs(int(g)-int(ln.Gan)) == 5 && i != 2 {
				rel = append(rel, fmt.Sprintf("流年干%s与原局%s干%s天干五合", ln.Gan, pilNames[i][:1]+"干", pl.Gan))
			}
		}
		facts = append(facts, schema.Fact{
			Key: "bazi.liunian", Label: "流年",
			Value: fmt.Sprintf("按立春界定，查询时刻处于%s年。%s。冲合伏吟只对照原局四柱列出，判断须写明取法，不得自行补三刑三会之外的关系。",
				ln, strings.Join(rel, "；")),
			Weight: schema.WeightCore,
		})

		// 近年干支表：±3 年，供「某年怎么样」类问题引用；表外的年份干支不得编造。
		var years []string
		for dy := -3; dy <= 3; dy++ {
			y := now.Year() + dy
			gz, yErr := calendar.YearPillar(time.Date(y, 6, 1, 12, 0, 0, 0, now.Location()))
			if yErr != nil {
				continue
			}
			primary := cangGanTable[gz.Zhi][0].gan
			years = append(years, fmt.Sprintf("%d%s（干%s/支本气%s）",
				y, gz, shiShen(day, gz.Gan), shiShen(day, primary)))
		}
		if len(years) > 0 {
			facts = append(facts, schema.Fact{
				Key: "bazi.liunian.table", Label: "近年干支表",
				Value:  strings.Join(years, " · ") + "（按立春换年；表外年份不得自行推干支，可提示用户单独起盘）",
				Weight: schema.WeightNormal,
			})
		}
	}

	return facts
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
