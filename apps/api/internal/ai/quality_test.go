package ai

import (
	"fmt"
	"strings"
	"testing"
)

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
