package daliuren

import (
	"fmt"
	"strings"

	"github.com/huayuehua15-netizen/mingyun/paipan/calendar"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

// BuildFacts 从盘面重建完整事实清单，供追问快照恢复使用。
func BuildFacts(p Payload) []schema.Fact {
	return buildFacts(p)
}

func buildFacts(p Payload) []schema.Fact {
	facts := []schema.Fact{
		{
			Key:    "daliuren.month_general",
			Label:  "月将",
			Value:  p.MonthGeneral.String(),
			Weight: schema.WeightCore,
		},
		{
			Key:    "daliuren.day",
			Label:  "日干支",
			Value:  p.DayGan.String() + p.DayZhi.String(),
			Weight: schema.WeightCore,
		},
		{
			Key:    "daliuren.hour",
			Label:  "占时",
			Value:  p.HourZhi.String() + "时",
			Weight: schema.WeightCore,
		},
		{
			Key:    "daliuren.sike",
			Label:  "四课",
			Value:  siKeText(p.SiKe),
			Weight: schema.WeightCore,
		},
		{
			Key:    "daliuren.sanchuan",
			Label:  "三传",
			Value:  chuanText(p.SanChuan) + "。综合信号档位：" + signalTierText(p),
			Weight: schema.WeightCore,
		},
		{
			Key:    "daliuren.keti",
			Label:  "课体",
			Value:  p.Gate + " · " + p.KeTi,
			Weight: schema.WeightCore,
		},
		{
			Key:    "daliuren.tianjiang",
			Label:  "十二天将",
			Value:  jiangText(p.TianPan),
			Weight: schema.WeightCore,
		},
		{
			Key:    "daliuren.xunkong",
			Label:  "旬空",
			Value:  p.XunKong[0].String() + "、" + p.XunKong[1].String(),
			Weight: schema.WeightCore,
		},
	}

	for i, k := range p.SiKe {
		facts = append(facts, schema.Fact{
			Key:    fmt.Sprintf("daliuren.sike.%d", i+1),
			Label:  k.Name,
			Value:  fmt.Sprintf("%s上%s · %s", k.Lower, k.Upper, k.Relation),
			Weight: schema.WeightNormal,
			Anchor: fmt.Sprintf("/payload/si_ke/%d", i),
		})
	}

	for i, c := range p.SanChuan {
		facts = append(facts, schema.Fact{
			Key:    fmt.Sprintf("daliuren.chuan.%d", i+1),
			Label:  c.Name,
			Value:  fmt.Sprintf("%s（%s宫）· %s · %s", c.Branch, c.Palace, c.LiuQin, c.TianJiang),
			Weight: schema.WeightCore,
			Anchor: fmt.Sprintf("/payload/san_chuan/%d", i),
		})
	}

	for i, tp := range p.TianPan {
		value := fmt.Sprintf("天盘%s · %s · %s", tp.Heaven, tp.LiuQin, tp.TianJiang)
		if len(tp.ShenSha) > 0 {
			value += " · " + strings.Join(tp.ShenSha, "、")
		}
		facts = append(facts, schema.Fact{
			Key:    fmt.Sprintf("daliuren.palace.%d", i+1),
			Label:  "地盘" + tp.Earth.String(),
			Value:  value,
			Weight: schema.WeightNormal,
			Anchor: fmt.Sprintf("/payload/tian_pan/%d", i),
		})
	}

	if len(p.ShenSha) > 0 {
		parts := make([]string, 0, len(p.ShenSha))
		for _, s := range p.ShenSha {
			parts = append(parts, s.Name+"在"+s.Zhi.String())
		}
		facts = append(facts, schema.Fact{
			Key:    "daliuren.shensha",
			Label:  "神煞",
			Value:  strings.Join(parts, "，"),
			Weight: schema.WeightNormal,
		})
	}

	if fact, ok := yingQiFact(p); ok {
		facts = append(facts, fact)
	}

	return facts
}

// yingQiFact 由引擎先算好三传、旬空、驿马距日辰的地支日数，避免模型自行推算
// 六十甲子日序时算错“约 N 日内”的窗口。与六爻应期参考保持同一口径。
func yingQiFact(p Payload) (schema.Fact, bool) {
	if !p.DayZhi.Valid() || len(p.SanChuan) == 0 {
		return schema.Fact{}, false
	}
	offset := func(z calendar.Zhi) string {
		if !z.Valid() {
			return ""
		}
		d := (int(z) - int(p.DayZhi) + 12) % 12
		if d == 0 {
			return z.String() + "（当日，第0日）"
		}
		return fmt.Sprintf("%s（约%d日后）", z.String(), d)
	}

	parts := make([]string, 0, 4)
	chuan := make([]string, 0, len(p.SanChuan))
	for _, c := range p.SanChuan {
		if text := offset(c.Branch); text != "" {
			chuan = append(chuan, c.Name+text)
		}
	}
	if len(chuan) > 0 {
		parts = append(parts, "三传："+strings.Join(chuan, "、"))
	}
	kong := make([]string, 0, 2)
	for _, z := range p.XunKong {
		if text := offset(z); text != "" {
			kong = append(kong, text)
		}
	}
	if len(kong) > 0 {
		parts = append(parts, "旬空："+strings.Join(kong, "、")+"出空换旬")
	}
	for _, s := range p.ShenSha {
		if s.Name == "驿马" {
			if text := offset(s.Zhi); text != "" {
				parts = append(parts, "驿马："+text)
			}
			break
		}
	}
	if len(parts) == 0 {
		return schema.Fact{}, false
	}
	return schema.Fact{
		Key:    "daliuren.yingqi",
		Label:  "应期参考",
		Value:  fmt.Sprintf("自日辰%s起算（当日为第0日）：%s", p.DayGan.String()+p.DayZhi.String(), strings.Join(parts, "；")),
		Weight: schema.WeightCore,
		Anchor: "/payload/san_chuan",
	}, true
}

func siKeText(sike []SiKe) string {
	parts := make([]string, 0, len(sike))
	for _, k := range sike {
		parts = append(parts, fmt.Sprintf("%d课%s上%s（%s）", k.Index, k.Lower, k.Upper, k.Relation))
	}
	return strings.Join(parts, "；")
}

func chuanText(chuan []Chuan) string {
	parts := make([]string, 0, len(chuan))
	for _, c := range chuan {
		parts = append(parts, fmt.Sprintf("%s%s（%s，%s，%s）", c.Name, c.Branch, c.Palace, c.LiuQin, c.TianJiang))
	}
	return strings.Join(parts, " → ")
}

// signalTierText 把三传所乘天将与旬空折成课式的粗算信号档，供解读校准笃定度。
// 口径取大六壬入门断：初传为发用、权重最高；吉将加、凶将减，传落旬空再减；
// 贵人/六合/青龙/太常/太阴/天后为吉，螣蛇/白虎/玄武/天空为凶，朱雀/勾陈中性。
// 这是参考档而非细断，不替用户或模型下最终吉凶结论。
func signalTierText(p Payload) string {
	score := 0
	weights := []int{2, 1, 1}
	for i, c := range p.SanChuan {
		w := 1
		if i < len(weights) {
			w = weights[i]
		}
		switch c.TianJiang {
		case "贵人", "六合", "青龙", "太常", "太阴", "天后":
			score += w
		case "螣蛇", "白虎", "玄武", "天空":
			score -= w
		}
		if c.Branch == p.XunKong[0] || c.Branch == p.XunKong[1] {
			score--
		}
	}
	switch {
	case score >= 2:
		return "强"
	case score >= 0:
		return "中"
	default:
		return "弱"
	}
}

func jiangText(tian []TianPanPalace) string {
	parts := make([]string, 0, len(tian))
	for _, tp := range tian {
		parts = append(parts, fmt.Sprintf("%s宫%s·%s", tp.Earth, tp.Heaven, tp.TianJiang))
	}
	return strings.Join(parts, "，")
}
