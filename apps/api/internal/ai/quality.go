package ai

import (
	"fmt"
	"strings"
)

// 2027-01-02 改版：旧版在这里列举「空话 / 拒答」禁用词并在命中后强制重写
// （时机未到、看情况、不确定、盘面没有给出……）。用户反馈这说明解读被捆得
// 太死、不像真在读卦，本次移除该镜检查与重写；只保留「重新解读」时判断
// 新版是否与上一版近乎照抄的相似度检查。

// similarityThreshold 是「重新解读」新版与上一版论证部分可接受的最高 3-gram
// 重合度。抬到 0.9 温度并轮换角度后，绝大多数新版会明显低于此值；只有当模型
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
// 提醒，要求换一套讲法重写，而不是同义改写。相似度只作提示，不复述正文。
func AppendDivergenceReminder(messages []Message, ratio float64) []Message {
	out := make([]Message, 0, len(messages)+1)
	out = append(out, messages...)
	out = append(out, Message{
		Role: "system",
		Content: fmt.Sprintf("这一版与你刚写的上一版在句式上重合度约 %d%%，读起来像是同义改写，用户会觉得「重新解读」没起作用。"+
			"请保持盘面事实与结论方向不变，换一套讲法重写：换一条切入依据、换段落先后、换判断句的表达方式，不要复用上一版的整句。"+
			"四段标题保持「盘面要点 / 断语 / 应期与走向 / 建议」不变，其余按盘面事实来。",
			int(ratio*100+0.5)),
	})
	return out
}

// NeedsDivergenceRepair 判断新版是否与上一版雷同到需要重写。
func NeedsDivergenceRepair(ratio float64) bool {
	return ratio >= similarityThreshold
}
