package ai

import (
	"fmt"
	"strings"
)

// fluffPhrases 是解读里最容易被用户当成「废话」的套话。提示词已经禁止，
// 这里再做一次确定性检查：命中时不直接拦截，而是让模型重写一次，避免
// 把「时机未到」「看情况」这种没有信息量的句子当成解读结果发出去。
var fluffPhrases = []string{
	"时机未到",
	"时候未到",
	"时机还不成熟",
	"顺其自然",
	"保持耐心",
	"放平心态",
	"静待",
	"观望",
	"因人而异",
	"看情况",
	"不好说",
	"说不准",
	"具体问题具体分析",
	"具体还需结合实际情况",
	"还需结合实际情况",
	"多行善事",
	"积德行善",
	"一切随缘",
	"时间会给出答案",
	"不宜操之过急",
	"稳住心态",
	"视情况而定",
	"结合自身情况",
	"仅供参考",
	"没有标准答案",
	"见仁见智",
	"仁者见仁",
	"信则有",
}

// refusalPhrases 是“只拒答、不回答”或把判断推回给用户的典型说法。命中后让
// 模型重写一次：要求先给方向、区间或条件；盘面没有直接给的细节按常理补充。
var refusalPhrases = []string{
	"盘面不足以判断",
	"这张盘不足以判断",
	"盘面不足以稳妥判断",
	"盘面不足以",
	"盘面不足",
	"无法判断",
	"不能判断",
	"难以判断",
	"无从判断",
	"无法确定",
	"不能确定",
	"难以确定",
	"不确定",
	"盘面未提供",
	"盘面未给出",
	"盘面没有提供",
	"盘面没有给出",
	"盘面没有直接给",
	"盘面没有直接给到",
	"盘面不给",
	"没有明确日期",
}

// QualityIssues 返回空话或拒答命中的位置描述；空切片表示通过。
func QualityIssues(text string) []string {
	var issues []string
	for _, phrase := range fluffPhrases {
		if strings.Contains(text, phrase) {
			issues = append(issues, "出现空话："+phrase)
		}
	}
	for _, phrase := range refusalPhrases {
		if strings.Contains(text, phrase) {
			issues = append(issues, "出现拒答/打太极："+phrase)
		}
	}
	return issues
}

// AppendQualityReminder 在原消息后追加一条 system 提醒，要求模型重写。
// 提醒只复述问题类型，不把用户的追问原文再放大一遍。
func AppendQualityReminder(messages []Message, issues []string) []Message {
	out := make([]Message, 0, len(messages)+1)
	out = append(out, messages...)
	out = append(out, Message{
		Role: "system",
		Content: "上一版输出存在以下问题：" + strings.Join(issues, "；") +
			"。这会被用户视为打太极。请整篇重写：第一句直接给出判断、比例、档位、时间窗口或首选方案，数值与窗口按本盘事实重新取值，删掉这些空话、拒答和「不确定/盘面没有给出」的说法；不要套「倾向+前提+反转条件」模板。盘面没有直接给细节时按「盘面判断 + 常理补充」作答；事实标注信号强弱弱档时，明写「这盘信号偏弱」，同时仍要给方向、保守区间和明确的下一步动作，不得借此躲开问题；问选哪个就直接排序并给首选。其余仍按原来的格式与盘面事实约束。",
	})
	return out
}

// similarityThreshold 是「重新解读」新版与上一版论证部分可接受的最高 3-gram
// 重合度。抬到 0.9 温度并轮换主视角后，绝大多数新版会明显低于此值；只有当模型
// 仍近乎逐句照抄时才判为「没真正重写」，触发一次带分歧提醒的重写。取经验值。
const similarityThreshold = 0.62

// SimilarityRatio 返回两段解读在「断语及之后」论证部分的字符 3-gram Dice 相似度，
// 取值 0–1。刻意跳过「盘面要点」段——同一张盘的盘面事实本就应该一致，纳入会把
// 合理重复误判成模板化。任一方可论证文本为空时返回 0。
func SimilarityRatio(a, b string) float64 {
	ga := readingNgrams(argumentPart(a), 3)
	gb := readingNgrams(argumentPart(b), 3)
	if len(ga) == 0 || len(gb) == 0 {
		return 0
	}
	// 遍历较小集合，减少查表次数。
	if len(ga) > len(gb) {
		ga, gb = gb, ga
	}
	inter := 0
	for g := range ga {
		if _, ok := gb[g]; ok {
			inter++
		}
	}
	return 2 * float64(inter) / float64(len(ga)+len(gb))
}

// argumentPart 截取「## 断语」标题之后到结尾的正文，作为相似度比较的对象；
// 找不到断语标题时退回全文，保证老格式或异常正文也能比较。
func argumentPart(text string) string {
	if idx := strings.Index(text, "## 断语"); idx >= 0 {
		return text[idx:]
	}
	return text
}

// readingNgrams 去掉标题行、标点与非汉字后，切出定长字符 n-gram 集合。
// 只留汉字可避免数字、占位符和换行造成的噪声，聚焦真正的句式雷同。
func readingNgrams(text string, n int) map[string]struct{} {
	var b strings.Builder
	for _, r := range text {
		if r >= 0x4E00 && r <= 0x9FFF {
			b.WriteRune(r)
		}
	}
	runes := []rune(b.String())
	set := make(map[string]struct{}, len(runes))
	if n <= 0 || len(runes) < n {
		if len(runes) > 0 {
			set[string(runes)] = struct{}{}
		}
		return set
	}
	for i := 0; i+n <= len(runes); i++ {
		set[string(runes[i:i+n])] = struct{}{}
	}
	return set
}

// AppendDivergenceReminder 在「重新解读」新版仍与上一版高度雷同时追加 system
// 提醒，要求换一套论证骨架整篇重写，而不是同义改写。相似度只作提示，不复述正文。
func AppendDivergenceReminder(messages []Message, ratio float64) []Message {
	out := make([]Message, 0, len(messages)+1)
	out = append(out, messages...)
	out = append(out, Message{
		Role: "system",
		Content: fmt.Sprintf("这一版与你刚写的上一版论证句式重合度约 %d%%，属于同义改写，用户会认为「重新解读」没起作用。"+
			"请保持盘面事实与结论方向不变，但整篇换一套论证骨架：换开头切入的那条依据、换段落内部先说什么后说什么、"+
			"换判断句的表达方式，不得复用上一版的整句；成数、档位、时间窗口按本盘重新取值。"+
			"仍严格输出「盘面要点 / 断语 / 应期与走向 / 建议」四段，标题逐字一致，其余按原来的盘面事实约束。",
			int(ratio*100+0.5)),
	})
	return out
}

// NeedsDivergenceRepair 判断新版是否与上一版雷同到需要重写。
func NeedsDivergenceRepair(ratio float64) bool {
	return ratio >= similarityThreshold
}
