package liuyao

import (
	"fmt"
	"strings"

	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

var yaoNames = [6]string{"初", "二", "三", "四", "五", "上"}

func yaoLabel(pos int) string {
	if pos < 1 || pos > 6 {
		return "?"
	}
	return yaoNames[pos-1] + "爻"
}

// buildFacts 把盘面压成给 AI 的事实清单。
// 事实要短、要准、要能指回 payload；模型只依据事实说话，不允许自己推演。
func buildFacts(p Payload) []schema.Fact {
	facts := make([]schema.Fact, 0, 16)

	facts = append(facts, schema.Fact{
		Key:    "liuyao.gua",
		Label:  "本卦",
		Value:  fmt.Sprintf("%s（%s·%s，宫五行%s）", p.GuaName, p.Palace, p.Rank, p.PalaceWuXing),
		Anchor: "/payload/gua_name",
		Weight: schema.WeightCore,
	})

	if p.ChangedGua != "" {
		facts = append(facts, schema.Fact{
			Key:    "liuyao.changed_gua",
			Label:  "变卦",
			Value:  fmt.Sprintf("%s（%s）", p.ChangedGua, p.ChangedPalace),
			Anchor: "/payload/changed_gua",
			Weight: schema.WeightCore,
		})
	}

	shi, ying := findLine(p.Lines, p.ShiYao), findLine(p.Lines, p.YingYao)
	if shi != nil && ying != nil {
		facts = append(facts, schema.Fact{
			Key:   "liuyao.shi_ying",
			Label: "世应",
			Value: fmt.Sprintf("世在%s（%s%s%s·%s）；应在%s（%s%s%s·%s）",
				yaoLabel(shi.Position), shi.Gan, shi.Zhi, shi.WuXing, shi.LiuQin,
				yaoLabel(ying.Position), ying.Gan, ying.Zhi, ying.WuXing, ying.LiuQin),
			Anchor: "/payload/shi_yao",
			Weight: schema.WeightCore,
		})
	}

	facts = append(facts, schema.Fact{
		Key:    "liuyao.calendar",
		Label:  "月建日辰",
		Value:  fmt.Sprintf("月建%s，日辰%s", p.MonthGanZhi, p.DayGanZhi),
		Anchor: "/payload/month_zhi",
		Weight: schema.WeightCore,
	})

	facts = append(facts, schema.Fact{
		Key:    "liuyao.xunkong",
		Label:  "旬空",
		Value:  fmt.Sprintf("%s、%s", p.XunKong[0], p.XunKong[1]),
		Anchor: "/payload/xun_kong",
		Weight: schema.WeightCore,
	})

	if fact, ok := shenShaFact(p); ok {
		facts = append(facts, fact)
	}

	if fact, ok := yingQiFact(p); ok {
		facts = append(facts, fact)
	}

	if p.UseShen != nil {
		facts = append(facts, schema.Fact{
			Key:    "liuyao.topic",
			Label:  "问事类别",
			Value:  p.UseShen.TopicLabel,
			Anchor: "/payload/use_shen/topic",
			Weight: schema.WeightCore,
		})
		facts = append(facts, schema.Fact{
			Key:    "liuyao.use_shen",
			Label:  "用神",
			Value:  p.UseShen.FactValue(),
			Anchor: "/payload/use_shen",
			Weight: schema.WeightCore,
		})
		if fact, ok := useShenStateFact(p); ok {
			facts = append(facts, fact)
		}
		if p.UseShen.Topic == TopicSurname {
			if value := p.UseShen.SurnameFactValue(); value != "" {
				facts = append(facts, schema.Fact{
					Key:    "liuyao.surname",
					Label:  "姓氏候选",
					Value:  value,
					Anchor: "/payload/use_shen/surname_hints",
					Weight: schema.WeightCore,
				})
			}
		}
	}

	for i, l := range p.Lines {
		facts = append(facts, schema.Fact{
			Key:    fmt.Sprintf("liuyao.line.%d", l.Position),
			Label:  yaoLabel(l.Position),
			Value:  lineValue(l),
			Anchor: fmt.Sprintf("/payload/lines/%d", i),
			Weight: lineWeight(l),
		})
	}

	for i, l := range p.Lines {
		if l.Change == nil {
			continue
		}
		value := fmt.Sprintf("%s变%s%s%s·%s", yaoLabel(l.Position), l.Change.Gan, l.Change.Zhi, l.Change.WuXing, l.Change.LiuQin)
		if l.Change.Relation != "" {
			value += "，" + l.Change.Relation
		}
		facts = append(facts, schema.Fact{
			Key:    fmt.Sprintf("liuyao.change.%d", l.Position),
			Label:  yaoLabel(l.Position) + "变爻",
			Value:  value,
			Anchor: fmt.Sprintf("/payload/lines/%d/change", i),
			Weight: schema.WeightCore,
		})
	}

	for i, f := range p.FuShen {
		facts = append(facts, schema.Fact{
			Key:    fmt.Sprintf("liuyao.fushen.%d", i+1),
			Label:  "伏神",
			Value:  fmt.Sprintf("%s%s%s伏于%s下", f.LiuQin, f.Gan, f.Zhi, yaoLabel(f.UnderPosition)),
			Anchor: fmt.Sprintf("/payload/fu_shen/%d", i),
			Weight: schema.WeightMinor,
		})
	}

	return facts
}

// BuildFacts 是 buildFacts 的导出入口，供 API 在只拿到本地盘面快照、
// 服务端内存已丢失时重建完整事实清单。
func BuildFacts(p Payload) []schema.Fact {
	return buildFacts(p)
}

// useShenStateFact 把主用神所在爻的旺衰与状态单独列成一条事实。
//
// 模型最容易在这里出错：知道“用神是父母”，却把月建下的相、休、囚、死
// 说反，或者把旬空、月破漏掉。事实里已有每爻的标记，但用神跨多爻时要先
// 找到对应爻位再读，仍可能读错；这里直接把结果摘出来，模型只需引用。
func useShenStateFact(p Payload) (schema.Fact, bool) {
	if p.UseShen == nil || len(p.UseShen.Primary) == 0 {
		return schema.Fact{}, false
	}

	parts := make([]string, 0, len(p.UseShen.Primary))
	bestScore := 0
	hasVisible := false
	hasFu := false
	hasMissing := false
	for _, name := range p.UseShen.Primary {
		found := false
		for _, c := range p.UseShen.Candidates {
			if c.Name != name {
				continue
			}
			for _, pos := range c.Positions {
				line := findLine(p.Lines, pos)
				if line == nil {
					continue
				}
				found = true
				if score := lineSignalScore(line.Marks, line.Moving); !hasVisible || score > bestScore {
					bestScore = score
					hasVisible = true
				}
				state := "无旺衰标记"
				if len(line.Marks) > 0 {
					state = strings.Join(line.Marks, "、")
				}
				if line.Moving {
					state += "、动"
					if line.Change != nil {
						state += "化" + line.Change.Gan + line.Change.Zhi + line.Change.WuXing + "·" + line.Change.LiuQin
						if line.Change.Relation != "" {
							state += "（" + line.Change.Relation + "）"
						}
					}
				}
				label := name
				if name == "世爻" || name == "应爻" {
					label += "（" + line.LiuQin + "）"
				}
				parts = append(parts, fmt.Sprintf("%s在%s（%s%s%s）：%s",
					label, yaoLabel(pos), line.Gan, line.Zhi, line.WuXing, state))
			}
			for _, pos := range c.FuPositions {
				found = true
				hasFu = true
				parts = append(parts, fmt.Sprintf("%s伏于%s下，伏神未出，不能按明现论旺衰", name, yaoLabel(pos)))
			}
		}
		if !found {
			hasMissing = true
			parts = append(parts, name+"不上卦")
		}
	}
	if len(parts) == 0 {
		return schema.Fact{}, false
	}

	tier := useShenSignalTier(bestScore, hasVisible, hasFu, hasMissing)
	return schema.Fact{
		Key:    "liuyao.use_shen_state",
		Label:  "用神旺衰",
		Value:  "判定口径：旺相休囚死按月建，日生/日扶/日克/日冲/日合按日辰，旬空与月破照录。综合信号档位：" + tier + "。" + strings.Join(parts, "；"),
		Anchor: "/payload/use_shen",
		Weight: schema.WeightCore,
	}, true
}

// lineSignalScore 把单爻的旺衰、日辰与空破标记折算成强弱分。
// 取《增删卜易》的粗口径：月建旺相与日生扶为加分，月破、日克、旬空、入墓为减分。
func lineSignalScore(marks []string, moving bool) int {
	score := 0
	for _, m := range marks {
		switch m {
		case "旺", "相":
			score += 2
		case "囚", "死":
			score -= 2
		case "日生", "日扶", "日合", "暗动":
			score++
		case "日克", "日冲", "旬空", "入墓":
			score--
		case "月破":
			score -= 2
		}
	}
	if moving {
		score++ // 动爻事在人为，信号更明确
	}
	return score
}

// useShenSignalTier 汇总各用神爻位，给出强/中/弱一档的综合信号。
func useShenSignalTier(bestScore int, hasVisible, hasFu, hasMissing bool) string {
	switch {
	case hasVisible:
		switch {
		case bestScore >= 2:
			return "强"
		case bestScore >= 0:
			return "中"
		default:
			return "弱"
		}
	case hasFu:
		return "弱（用神伏藏未出）"
	case hasMissing:
		return "弱（用神不上卦）"
	default:
		return "中"
	}
}

func findLine(lines []LinePayload, pos int) *LinePayload {
	for i := range lines {
		if lines[i].Position == pos {
			return &lines[i]
		}
	}
	return nil
}

func lineValue(l LinePayload) string {
	parts := []string{l.Kind, l.Gan + l.Zhi + l.WuXing, l.LiuQin, l.LiuShen}
	if l.Moving {
		parts = append(parts, "动")
	} else {
		parts = append(parts, "静")
	}
	if l.Shi {
		parts = append(parts, "世")
	}
	if l.Ying {
		parts = append(parts, "应")
	}
	if len(l.Marks) > 0 {
		parts = append(parts, strings.Join(l.Marks, "、"))
	}
	return strings.Join(parts, "｜")
}

// lineWeight 动爻是断卦关键，给核心权重；静爻可被裁剪。
func lineWeight(l LinePayload) schema.Weight {
	if l.Moving {
		return schema.WeightCore
	}
	return schema.WeightNormal
}

var branchOrder = []rune("子丑寅卯辰巳午未申酉戌亥")

// 六合：子丑、寅亥、卯戌、辰酉、巳申、午未。
var branchHe = map[rune]rune{
	'子': '丑', '丑': '子', '寅': '亥', '亥': '寅',
	'卯': '戌', '戌': '卯', '辰': '酉', '酉': '辰',
	'巳': '申', '申': '巳', '午': '未', '未': '午',
}

func branchIndex(r rune) int {
	for i, b := range branchOrder {
		if b == r {
			return i
		}
	}
	return -1
}

// branchOffset 返回从日支走到目标支还要几天（0 表示当日）。
func branchOffset(from, to rune) int {
	fi, ti := branchIndex(from), branchIndex(to)
	if fi < 0 || ti < 0 {
		return -1
	}
	return (ti - fi + 12) % 12
}

// dayGanZhiIndex 返回日干支在六十甲子中的序号，用于推算换旬。
func dayGanZhiIndex(ganZhi string) int {
	stems := []rune("甲乙丙丁戊己庚辛壬癸")
	branches := []rune("子丑寅卯辰巳午未申酉戌亥")
	rs := []rune(ganZhi)
	if len(rs) != 2 {
		return -1
	}
	for i := 0; i < 60; i++ {
		if stems[i%10] == rs[0] && branches[i%12] == rs[1] {
			return i
		}
	}
	return -1
}

// dayPhrase 把天数换成「当日 / 约 N 日后」，避免出现「约 0 日后」。
func dayPhrase(off int) string {
	if off == 0 {
		return "当日"
	}
	return fmt.Sprintf("约%d日后", off)
}

// yingQiFact 把「用神值日、冲、合、出空」换算成自起卦日起的天数，作为应期
// 候选交给模型取舍。它只做确定性的日期换算，不替模型选哪一组，也不新增
// 盘面之外的神煞或应期规则。
func yingQiFact(p Payload) (schema.Fact, bool) {
	if p.UseShen == nil || len(p.DayGanZhi) < 2 || len(p.XunKong) < 2 {
		return schema.Fact{}, false
	}
	dayRunes := []rune(p.DayGanZhi)
	dayZhi := dayRunes[len(dayRunes)-1]

	names := make(map[string]bool, len(p.UseShen.Primary))
	for _, name := range p.UseShen.Primary {
		names[name] = true
	}
	if len(names) == 0 {
		return schema.Fact{}, false
	}

	type target struct {
		position int
		name     string
		zhi      rune
		fu       bool
	}
	var targets []target
	type targetKey struct {
		position int
		fu       bool
	}
	seen := make(map[targetKey]bool)
	for _, c := range p.UseShen.Candidates {
		if !names[c.Name] {
			continue
		}
		for _, pos := range c.Positions {
			key := targetKey{position: pos}
			if seen[key] {
				continue
			}
			if line := findLine(p.Lines, pos); line != nil {
				seen[key] = true
				zhi := []rune(line.Zhi)
				if len(zhi) == 1 {
					targets = append(targets, target{position: pos, name: c.Name, zhi: zhi[0]})
				}
			}
		}
		for _, pos := range c.FuPositions {
			key := targetKey{position: pos, fu: true}
			if seen[key] {
				continue
			}
			seen[key] = true
			targets = append(targets, target{position: pos, name: c.Name, fu: true})
		}
	}
	if len(targets) == 0 {
		return schema.Fact{}, false
	}

	var parts []string
	for i, t := range targets {
		if i >= 3 {
			break
		}
		if t.fu {
			parts = append(parts, fmt.Sprintf("用神%s伏于%s下，需按伏神出伏取应，日期不在此列", t.name, yaoLabel(t.position)))
			continue
		}
		zhi := t.zhi
		zhiName := string(zhi)
		chong := branchOrder[(branchIndex(zhi)+6)%12]
		he := branchHe[zhi]
		off := branchOffset(dayZhi, zhi)
		chongOff := branchOffset(dayZhi, chong)
		heOff := branchOffset(dayZhi, he)
		parts = append(parts, fmt.Sprintf(
			"用神%s在%s（%s）：值%s日%s；冲%s日%s；合%s日%s",
			t.name, yaoLabel(t.position), zhiName, zhiName, dayPhrase(off),
			string(chong), dayPhrase(chongOff), string(he), dayPhrase(heOff)))
	}

	xun := "?"
	if idx := dayGanZhiIndex(p.DayGanZhi); idx >= 0 {
		xun = fmt.Sprintf("%d", 10-idx%10)
	}

	value := fmt.Sprintf("自日辰%s起算（当日为第0日）：%s；旬空%s、%s，约%s日后出空换旬。以上只是规则候选，取哪一组要结合用神旺衰、动静与所问之事。",
		p.DayGanZhi, strings.Join(parts, "；"), p.XunKong[0], p.XunKong[1], xun)

	return schema.Fact{
		Key:    "liuyao.yingqi",
		Label:  "应期参考",
		Value:  value,
		Weight: schema.WeightNormal,
	}, true
}
