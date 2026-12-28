package ai

import (
	"strings"

	"github.com/huayuehua15-netizen/mingyun/paipan/bazi"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

// auditBaziContent 八字盘面事实校验：
//  1. 十神张冠李戴——「干支 + 是/为 + 十神」必须与日主推算一致（八字最常见的编造）；
//  2. 神煞越界——盘面没有的驿马桃花等不得写成命中所有；
//  3. 强弱档位矛盾——断言的档位与引擎综合信号档位不一致；
//  4. 大运越界——「走X运」的干支必须在盘面大运表内；
//  5. 日主写错——「日主是X」必须与排盘一致。
func auditBaziContent(text string, chart schema.Chart) []string {
	var issues []string
	blob := factsBlob(chart.Facts)
	if blob == "" {
		return issues
	}
	dayGan := baziDayMaster(chart.Facts)

	seen := map[string]bool{}
	add := func(msg string) {
		if !seen[msg] {
			seen[msg] = true
			issues = append(issues, msg)
		}
	}

	// 1. 十神一致性：扫描全部干支二元组，检查其后短窗口内的十神标注。
	rs := []rune(text)
	for i := 0; i+1 < len(rs); i++ {
		if !isGanRune(rs[i]) || !isZhiRune(rs[i+1]) {
			continue
		}
		gan, zhi := string(rs[i]), string(rs[i+1])
		end := i + 2 + 10
		if end > len(rs) {
			end = len(rs)
		}
		window := string(rs[i+2 : end])
		// 窗口里再出现别的干支就放弃断言，避免多干支句误伤。
		if containsGanzhi(window) {
			continue
		}
		if cut := splitAtPunct(window); cut != window {
			window = cut
		}
		t := mentionedShiShen(window)
		if t == "" {
			continue
		}
		if dayGan == "" {
			continue
		}
		expect := map[string]bool{
			bazi.ShiShenFor(dayGan, gan):                        true,
			bazi.ShiShenFor(dayGan, bazi.BranchPrimaryGan(zhi)): true,
		}
		if !expect[t] {
			add("十神标注与日主不符：" + gan + zhi + " 对日主" + dayGan + "不是" + t)
		}
	}

	// 2. 神煞越界。
	for _, name := range []string{"驿马", "桃花", "华盖", "天乙贵人", "文昌", "羊刃"} {
		if strings.Contains(text, name) && !strings.Contains(blob, name) {
			add("出现盘面事实之外的神煞：" + name)
		}
	}

	// 3. 强弱档位矛盾（只在正文恰好断言一个档位时判定）。
	if factsTier := baziStrengthTier(chart.Facts); factsTier != "" {
		var hit []string
		for _, tier := range []string{"身强", "偏旺", "中和", "偏弱", "身弱"} {
			if strings.Contains(text, tier) {
				hit = append(hit, tier)
			}
		}
		if len(hit) == 1 && hit[0] != factsTier {
			// 「身弱」与「偏弱」各算一档，但避免与「疑从弱」等描述重复计。
			add("强弱档位与盘面矛盾：正文说" + hit[0] + "，盘面档位为" + factsTier)
		}
	}

	// 4. 「走/行/入 + 干支 + 运」必须在盘面大运或流年表内。
	for i := 0; i+3 < len(rs); i++ {
		if rs[i] != '走' && rs[i] != '行' && rs[i] != '入' {
			continue
		}
		if isGanRune(rs[i+1]) && isZhiRune(rs[i+2]) && rs[i+3] == '运' {
			gz := string(rs[i+1 : i+3])
			if !strings.Contains(blob, gz) {
				add("大运/流年越界：" + gz + " 不在盘面运程表内")
			}
		}
	}

	// 5. 日主断言。
	if dayGan != "" {
		for _, marker := range []string{"日主是", "日主为", "日元是", "日元为"} {
			idx := strings.Index(text, marker)
			if idx < 0 {
				continue
			}
			r := []rune(text[idx+len(marker):])
			if len(r) > 0 && isGanRune(r[0]) && string(r[0]) != dayGan {
				add("日主写错：正文说" + string(r[0]) + "，盘面为" + dayGan)
			}
		}
	}

	return issues
}

var ganRunes = "甲乙丙丁戊己庚辛壬癸"
var zhiRunes = "子丑寅卯辰巳午未申酉戌亥"

func isGanRune(r rune) bool { return strings.ContainsRune(ganRunes, r) }
func isZhiRune(r rune) bool { return strings.ContainsRune(zhiRunes, r) }

func containsGanzhi(s string) bool {
	rs := []rune(s)
	for i := 0; i+1 < len(rs); i++ {
		if isGanRune(rs[i]) && isZhiRune(rs[i+1]) {
			return true
		}
	}
	return false
}

func splitAtPunct(s string) string {
	for _, p := range []string{"，", "。", "；", "、", "：", "\n", "（", "）", ",", "."} {
		if idx := strings.Index(s, p); idx >= 0 {
			return s[:idx]
		}
	}
	return s
}

func mentionedShiShen(window string) string {
	for _, t := range []string{"比肩", "劫财", "食神", "伤官", "偏财", "正财", "七杀", "正官", "偏印", "正印"} {
		if strings.Contains(window, t) {
			return t
		}
	}
	return ""
}

// baziDayMaster 从「日主」事实取日干名。
func baziDayMaster(facts []schema.Fact) string {
	v := factValue(facts, "日主")
	if v == "" {
		return ""
	}
	r := []rune(v)
	if len(r) > 0 && isGanRune(r[0]) {
		return string(r[0])
	}
	return ""
}

// baziStrengthTier 从「日主强弱」事实取综合信号档位。
func baziStrengthTier(facts []schema.Fact) string {
	v := factValue(facts, "日主强弱")
	_, rest, ok := strings.Cut(v, "综合信号档位：")
	if !ok {
		return ""
	}
	for _, tier := range []string{"身强", "偏旺", "中和", "偏弱", "身弱"} {
		if strings.HasPrefix(rest, tier) {
			return tier
		}
	}
	return ""
}
