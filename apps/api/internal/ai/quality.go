package ai

import "strings"

// fluffPhrases 是解读里最容易被用户当成「废话」的套话。提示词已经禁止，
// 这里再做一次确定性检查：命中时不直接拦截，而是让模型重写一次，避免
// 把「时机未到」这种没有信息量的句子当成解读结果发出去。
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
	"具体还需结合实际情况",
	"多行善事",
	"积德行善",
	"一切随缘",
	"时间会给出答案",
	"不宜操之过急",
	"稳住心态",
}

// refusalPhrases 是“只拒答、不回答”的典型结尾。命中后让模型重写一次，
// 要求先给方向、区间或条件；盘面没有直接给的细节可以按常理补充。
var refusalPhrases = []string{
	"盘面不足以判断",
	"这张盘不足以判断",
	"盘面不足以稳妥判断",
	"无法判断",
	"不能判断",
	"盘面未提供",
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
			issues = append(issues, "出现拒答："+phrase)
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
			"。请整篇重写：删掉这些空话或拒答，第一句直接回答所问并给出程度；盘面不够具体时按「盘面判断 + 常理补充」作答，先给方向、区间或条件，不得只用「盘面不足 / 无法判断」收尾。应期落到具体窗口并写明取法（值日 / 冲 / 合 / 出空 / 宫位承接），其余仍按原来的格式与盘面事实约束。",
	})
	return out
}
