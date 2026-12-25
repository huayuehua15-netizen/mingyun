package ai

import (
	"fmt"
	"strings"
	"testing"
)

func TestQualityIssues(t *testing.T) {
	cases := []struct {
		name string
		text string
		want int
	}{
		{"干净文本", "## 断语\n因为世爻得日生，所以这次偏能通过。应期看下一个申日。", 0},
		{"单个空话", "这件事时机未到，先等等。", 1},
		{"多个空话", "顺其自然，保持耐心，时间会给出答案。", 3},
		{"普通词不误判", "等结果出来再定，期间把材料核对一遍。", 0},
		{"只拒答", "这张盘不足以判断，建议另起一卦。", 1},
		{"把缺口当结论", "盘面没有直接给出具体分数，无法确定。", 2},
		{"不确定打太极", "这两个岗位能不能录取不确定，需要看情况。", 2},
		{"直接给区间", "按盘面强弱判断，测试岗约六到七成，优先推进周五面试。", 0},
	}
	for _, c := range cases {
		if got := QualityIssues(c.text); len(got) != c.want {
			t.Fatalf("%s：命中 %d 条（%v），期望 %d 条", c.name, len(got), got, c.want)
		}
	}
}

func TestAppendQualityReminderKeepsOriginal(t *testing.T) {
	msgs := []Message{{Role: "system", Content: "s"}, {Role: "user", Content: "u"}}
	out := AppendQualityReminder(msgs, []string{"出现空话：时机未到"})
	if len(out) != 3 {
		t.Fatalf("追加后应有 3 条消息，实为 %d", len(out))
	}
	if out[0].Content != "s" || out[1].Content != "u" {
		t.Fatal("原消息不应被改写")
	}
	if out[2].Role != "system" {
		t.Fatalf("提醒应为 system，实为 %s", out[2].Role)
	}
	if !strings.Contains(out[2].Content, "重新取值") || !strings.Contains(out[2].Content, "打太极") {
		t.Fatalf("提醒应要求按本盘重新取值并点明打太极问题，实际为 %s", out[2].Content)
	}
}

func TestSimilarityRatioDetectsParaphrase(t *testing.T) {
	// 断语几乎逐句照抄 → 高重合，应判为需要重写。
	base := "## 盘面要点\n用神父母持世，临月建旺。\n## 断语\n我判断这次考试能通过，把握约七成，主要看父母持世得月建生扶。应期落在下一个火土日。"
	copy := "## 盘面要点\n用神父母持世，临月建旺。\n## 断语\n我判断这次考试能通过，把握约七成，主要看父母持世得月建生扶。应期落在下一个火土日。"
	if r := SimilarityRatio(base, copy); !NeedsDivergenceRepair(r) {
		t.Fatalf("逐句照抄应判为雷同，实为 ratio=%.2f", r)
	}

	// 盘面要点相同、断语换一套论证 → 低重合，且必须证明盘面段没被纳入比较。
	diff := "## 盘面要点\n用神父母持世，临月建旺。\n## 断语\n文书之事关父母，此爻旺相不空，题目虽难仍能稳住；变爻回头生世，收尾比开头顺，通过问题不大。"
	if r := SimilarityRatio(base, diff); NeedsDivergenceRepair(r) {
		t.Fatalf("换论证骨架不应判雷同，实为 ratio=%.2f", r)
	}

	// 空文本或无断语段时安全返回。
	if r := SimilarityRatio("", base); r != 0 {
		t.Fatalf("空文本相似度应为 0，实为 %.2f", r)
	}
}

func TestAppendDivergenceReminderKeepsOriginal(t *testing.T) {
	msgs := []Message{{Role: "system", Content: "s"}, {Role: "user", Content: "u"}}
	out := AppendDivergenceReminder(msgs, 0.71)
	if len(out) != 3 {
		t.Fatalf("追加后应有 3 条消息，实为 %d", len(out))
	}
	if out[0].Content != "s" || out[1].Content != "u" {
		t.Fatal("原消息不应被改写")
	}
	if out[2].Role != "system" {
		t.Fatalf("提醒应为 system，实为 %s", out[2].Role)
	}
	if !strings.Contains(out[2].Content, "同义改写") || !strings.Contains(out[2].Content, "四段") {
		t.Fatalf("提醒应点明同义改写并要求四段，实际为 %s", out[2].Content)
	}
	if !strings.Contains(out[2].Content, fmt.Sprintf("%d%%", 71)) {
		t.Fatalf("提醒应带重合度百分比，实际为 %s", out[2].Content)
	}
}
