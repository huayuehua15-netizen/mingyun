package ziwei

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/huayuehua15-netizen/mingyun/paipan/calendar"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

// BuildFacts 从盘面重建完整事实清单，供追问快照恢复使用。
func BuildFacts(p Payload) []schema.Fact {
	return buildFactsAt(p, time.Now())
}

func buildFactsAt(p Payload, now time.Time) []schema.Fact {
	facts := []schema.Fact{
		{Key: "ziwei.year", Label: "生年", Value: p.YearGanZhi, Weight: schema.WeightCore},
		{Key: "ziwei.solar_birth", Label: "公历生日", Value: solarBirthText(p), Weight: schema.WeightCore},
		{Key: "ziwei.lunar", Label: "农历生日", Value: p.LunarDate, Weight: schema.WeightCore},
		{Key: "ziwei.ming_gong", Label: "命宫", Value: palaceFact(p, p.MingGong, "命宫"), Weight: schema.WeightCore},
		{Key: "ziwei.shen_gong", Label: "身宫", Value: palaceFact(p, p.ShenGong, "身宫"), Weight: schema.WeightCore},
		{Key: "ziwei.wu_xing_ju", Label: "五行局", Value: p.WuXingJu, Weight: schema.WeightCore},
		{Key: "ziwei.ziwei_pos", Label: "紫微位置", Value: p.ZiWeiPos.String() + "宫", Weight: schema.WeightCore},
		{Key: "ziwei.tianfu_pos", Label: "天府位置", Value: p.TianFuPos.String() + "宫", Weight: schema.WeightCore},
		{Key: "ziwei.sihua", Label: "生年四化", Value: sihuaText(p.SihuaYear), Weight: schema.WeightCore},
		{Key: "ziwei.daxian", Label: "大限起运", Value: daxianText(p.DaXian), Weight: schema.WeightCore},
	}
	if current, ok := currentDaXianFact(p, now); ok {
		facts = append(facts, current)
	}
	facts = append(facts, liuNianFacts(p, now)...)
	facts = append(facts, schema.Fact{
		Key: "ziwei.sanfang", Label: "命宫三方四正",
		Value:  sanfangText(p) + "。综合信号档位：" + sanfangSignalText(p),
		Weight: schema.WeightCore,
	})

	for i, palace := range p.Palaces {
		// 宫位地支显式写出，避免模型把“丙子”这类干支读成别的宫位。
		value := fmt.Sprintf("%s宫 · %s · 主星 %s · 辅星 %s",
			palace.Branch, palace.StemBranch, starText(palace.MajorStars), starText(palace.MinorStars))
		if palace.IsShen {
			value += " · 身宫"
		}
		if palace.DaxianRange != "" {
			value += " · 大限" + palace.DaxianRange
		}
		facts = append(facts, schema.Fact{
			Key:    fmt.Sprintf("ziwei.palace.%d", i),
			Label:  palaceLabel(palace.Name),
			Value:  value,
			Weight: schema.WeightNormal,
			Anchor: fmt.Sprintf("/payload/palaces/%d", i),
		})
	}

	return facts
}

// palaceLabel 统一宫位标签：命宫已经是“宫”字结尾，不再重复加“宫”。
func palaceLabel(name string) string {
	if strings.HasSuffix(name, "宫") {
		return name
	}
	return name + "宫"
}

func palaceFact(p Payload, branch calendar.Zhi, role string) string {
	for _, palace := range p.Palaces {
		if palace.Branch == branch {
			extra := ""
			if palace.Name != role {
				extra = "，" + palace.Name
			}
			value := fmt.Sprintf("%s在%s宫（%s%s）", role, branch, palace.StemBranch, extra)
			if len(palace.MajorStars) > 0 {
				value += " · 主星 " + starText(palace.MajorStars)
			}
			if len(palace.MinorStars) > 0 {
				value += " · 辅星 " + starText(palace.MinorStars)
			}
			return value
		}
	}
	return branch.String() + "宫"
}

func starText(stars []Star) string {
	if len(stars) == 0 {
		return "无"
	}
	parts := make([]string, 0, len(stars))
	for _, star := range stars {
		text := star.Name
		if star.Hua != "" {
			text += "化" + star.Hua
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, "、")
}

func sihuaText(sihua []Sihua) string {
	parts := make([]string, 0, len(sihua))
	for _, s := range sihua {
		parts = append(parts, s.Star+"化"+s.Hua)
	}
	return strings.Join(parts, "、")
}

func daxianText(dx []DaXian) string {
	if len(dx) == 0 {
		return "未定"
	}
	parts := make([]string, 0, len(dx))
	for _, d := range dx {
		name := palaceLabel(d.Name)
		if d.Name == "" {
			name = fmt.Sprintf("第%d限", d.Index)
		}
		r := strings.TrimSuffix(strings.TrimSpace(d.Range), "岁")
		if r == "" {
			r = fmt.Sprintf("%d—%d", d.StartAge, d.EndAge)
		}
		parts = append(parts, fmt.Sprintf("%s %s岁", name, r))
	}
	return fmt.Sprintf("%s起：%s", palaceLabel(dx[0].Name), strings.Join(parts, "、"))
}

var liuNianPalaceNames = [12]string{
	"命宫", "兄弟", "夫妻", "子女", "财帛", "疾厄",
	"迁移", "交友", "官禄", "田宅", "福德", "父母",
}

// liuNianFacts 按流年地支定流年命宫，流年天干起流年四化；按立春换年，
// 与排盘引擎年柱口径一致。流年十二宫从流年命宫起逆布，每宫同时标出
// 它落在本命哪一宫，避免把流年宫位和本命宫位混为一谈。
func liuNianFacts(p Payload, now time.Time) []schema.Fact {
	pillar, err := calendar.YearPillar(now)
	if err != nil || !pillar.Gan.Valid() || !pillar.Zhi.Valid() {
		return nil
	}
	year := now.Year()
	if mid, err := calendar.YearPillar(time.Date(now.Year(), 7, 1, 12, 0, 0, 0, now.Location())); err == nil && mid.String() != pillar.String() {
		year--
	}
	byBranch := make(map[calendar.Zhi]Palace, len(p.Palaces))
	for _, palace := range p.Palaces {
		byBranch[palace.Branch] = palace
	}
	natalName := func(branch calendar.Zhi) string {
		palace, ok := byBranch[branch]
		if !ok || palace.Name == "" {
			return "本命宫位未标"
		}
		return "本命" + palaceLabel(palace.Name)
	}

	out := []schema.Fact{
		{
			Key:    "ziwei.liunian",
			Label:  "流年",
			Value:  fmt.Sprintf("%d %s年（按立春换年）", year, pillar.String()),
			Weight: schema.WeightCore,
		},
	}

	mingBranch := pillar.Zhi
	mingLine := fmt.Sprintf("流年命宫在%s宫（%s）", mingBranch, natalName(mingBranch))
	if palace, ok := byBranch[mingBranch]; ok {
		mingLine += " · 主星 " + starText(palace.MajorStars) + " · 辅星 " + starText(palace.MinorStars)
	}
	out = append(out, schema.Fact{
		Key:    "ziwei.liunian_ming",
		Label:  "流年命宫",
		Value:  mingLine,
		Weight: schema.WeightCore,
	})

	sihuaParts := make([]string, 0, 4)
	for _, s := range sihuaFor(pillar.Gan, p.School).list {
		at := ""
		for _, palace := range p.Palaces {
			if palaceHasStar(palace, s.Star) {
				at = palaceLabel(palace.Name) + "(" + palace.Branch.String() + ")"
				break
			}
		}
		if at == "" {
			sihuaParts = append(sihuaParts, fmt.Sprintf("%s化%s（未上盘）", s.Star, s.Hua))
		} else {
			sihuaParts = append(sihuaParts, fmt.Sprintf("%s化%s在%s", s.Star, s.Hua, at))
		}
	}
	out = append(out, schema.Fact{
		Key:    "ziwei.liunian_sihua",
		Label:  "流年四化",
		Value:  pillar.Gan.String() + "干：" + strings.Join(sihuaParts, "、"),
		Weight: schema.WeightCore,
	})

	mapping := make([]string, 0, 12)
	for i, name := range liuNianPalaceNames {
		branch := calendar.Zhi(calendar.Mod(int(mingBranch)-i, 12))
		mapping = append(mapping, fmt.Sprintf("流年%s在%s（%s）", name, branch, natalName(branch)))
	}
	out = append(out, schema.Fact{
		Key:    "ziwei.liunian_palaces",
		Label:  "流年十二宫",
		Value:  strings.Join(mapping, "、"),
		Weight: schema.WeightNormal,
	})
	return out
}

func palaceHasStar(palace Palace, star string) bool {
	for _, s := range palace.MajorStars {
		if s.Name == star {
			return true
		}
	}
	for _, s := range palace.MinorStars {
		if s.Name == star {
			return true
		}
	}
	return false
}

func solarBirthText(p Payload) string {
	if s := strings.TrimSpace(p.SolarDate); s != "" {
		return s
	}
	if s := strings.TrimSpace(p.BirthDate); s != "" {
		return s
	}
	return "未记录"
}

func birthYear(p Payload) int {
	s := strings.TrimSpace(p.SolarDate)
	if s == "" {
		s = strings.TrimSpace(p.BirthDate)
	}
	if len(s) < 4 {
		return 0
	}
	year, err := strconv.Atoi(s[:4])
	if err != nil || year < 1 {
		return 0
	}
	return year
}

// currentDaXianFact 把当前日期、虚岁与现行大限直接写进事实。大限按虚岁起运，
// 避免模型拿生年干支猜今年年份，把已过或未到的限运当成“正走在”。
func currentDaXianFact(p Payload, now time.Time) (schema.Fact, bool) {
	year := birthYear(p)
	if year == 0 || len(p.DaXian) == 0 {
		return schema.Fact{}, false
	}
	age := now.Year() - year + 1
	if age < 1 {
		return schema.Fact{}, false
	}
	var current *DaXian
	for i := range p.DaXian {
		if age >= p.DaXian[i].StartAge && age <= p.DaXian[i].EndAge {
			current = &p.DaXian[i]
			break
		}
	}
	if current == nil {
		return schema.Fact{
			Key:    "ziwei.current_daxian",
			Label:  "现行大限",
			Value:  fmt.Sprintf("当前日期%s（虚岁%d）：未落入盘面所列十二大限范围", now.Format("2006-01-02"), age),
			Weight: schema.WeightCore,
		}, true
	}
	detail := palaceLabel(current.Name)
	for _, palace := range p.Palaces {
		if palace.Branch != current.Branch {
			continue
		}
		if palace.Name != "" {
			detail = palaceLabel(palace.Name)
		}
		stars := "主星 " + starText(palace.MajorStars)
		if len(palace.MinorStars) > 0 {
			stars += " · 辅星 " + starText(palace.MinorStars)
		}
		detail += "（" + stars + "）"
		break
	}
	rangeYears := ""
	if current.EndAge >= current.StartAge {
		rangeYears = fmt.Sprintf("（约%d—%d年）", year+current.StartAge-1, year+current.EndAge-1)
	}
	return schema.Fact{
		Key:    "ziwei.current_daxian",
		Label:  "现行大限",
		Value:  fmt.Sprintf("当前日期%s（虚岁%d）：正走%d—%d岁大限%s（已起运），%s", now.Format("2006-01-02"), age, current.StartAge, current.EndAge, rangeYears, detail),
		Weight: schema.WeightCore,
		Anchor: "/payload/da_xian",
	}, true
}

func sanfangSignalText(p Payload) string {
	ming := int(p.MingGong)
	sanfang := map[calendar.Zhi]bool{
		p.MingGong:                             true,
		calendar.Zhi(calendar.Mod(ming+4, 12)): true,
		calendar.Zhi(calendar.Mod(ming+8, 12)): true,
		calendar.Zhi(calendar.Mod(ming+6, 12)): true,
	}
	ji, xiong, huaJiOnMing, mingHasMain := 0, 0, false, false
	for _, palace := range p.Palaces {
		if !sanfang[palace.Branch] {
			continue
		}
		for _, s := range palace.MinorStars {
			switch s.Name {
			case "左辅", "右弼", "文昌", "文曲", "天魁", "天钺":
				ji++
			case "擎羊", "陀罗", "火星", "铃星", "地空", "地劫":
				xiong++
			}
		}
		if palace.Branch == p.MingGong {
			if len(palace.MajorStars) > 0 {
				mingHasMain = true
			}
			for _, s := range append(append([]Star{}, palace.MajorStars...), palace.MinorStars...) {
				if s.Hua == "忌" {
					huaJiOnMing = true
				}
			}
		}
	}
	score := ji - xiong
	if mingHasMain {
		score += 2
	}
	if huaJiOnMing {
		score -= 3
	}
	switch {
	case score >= 3:
		return "强（命宫得主星、三方四正吉星扶衬为主）"
	case score >= 1:
		return "中（命宫有主星但辅煞参半，或有化吉缓解）"
	default:
		return "弱（命宫无主星、煞重或生年忌冲命，格局底色偏薄，需借大限流年补）"
	}
}

func sanfangText(p Payload) string {
	ming := int(p.MingGong)
	branches := []calendar.Zhi{
		p.MingGong,
		calendar.Zhi(calendar.Mod(ming+4, 12)),
		calendar.Zhi(calendar.Mod(ming+8, 12)),
		calendar.Zhi(calendar.Mod(ming+6, 12)),
	}
	parts := make([]string, 0, len(branches))
	for _, branch := range branches {
		for _, palace := range p.Palaces {
			if palace.Branch == branch {
				parts = append(parts, palace.Name+"("+branch.String()+")")
				break
			}
		}
	}
	return strings.Join(parts, "、")
}
