package ai

import "testing"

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
		{"带缺口的实答", "盘面没有直接给出具体分数，按常理你准备充分，整体偏中上，六成把握。", 0},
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
}
