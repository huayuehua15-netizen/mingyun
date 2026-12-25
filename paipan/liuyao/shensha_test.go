package liuyao

import (
	"strings"
	"testing"
)

func TestShenShaFact(t *testing.T) {
	payload := Payload{
		DayGanZhi: "己酉",
		Lines: []LinePayload{
			{Position: 1, Zhi: "亥"},
			{Position: 2, Zhi: "子"},
			{Position: 3, Zhi: "申"},
			{Position: 4, Zhi: "酉"},
			{Position: 5, Zhi: "午"},
			{Position: 6, Zhi: "丑"},
		},
	}
	fact, ok := shenShaFact(payload)
	if !ok {
		t.Fatal("己酉日应能取到神煞")
	}
	for _, want := range []string{
		"驿马在亥（初爻）",
		"桃花在午（五爻）",
		"华盖在丑（上爻）",
		"将星在酉（四爻）",
		"劫煞在寅（不上卦）",
		"灾煞在卯（不上卦）",
		"天乙贵人在子（二爻）、申（三爻）",
		"文昌在酉（四爻）",
		"羊刃在巳（不上卦）",
	} {
		if !strings.Contains(fact.Value, want) {
			t.Fatalf("神煞缺少 %q：%s", want, fact.Value)
		}
	}
	if fact.Weight != "core" {
		t.Fatalf("神煞属于核心取象事实，权重应为 core，实为 %s", fact.Weight)
	}
}

func TestShenShaYiMaAllDayBranches(t *testing.T) {
	want := map[string]string{
		"申": "寅", "子": "寅", "辰": "寅",
		"寅": "申", "午": "申", "戌": "申",
		"巳": "亥", "酉": "亥", "丑": "亥",
		"亥": "巳", "卯": "巳", "未": "巳",
	}
	for dayZhi, yiMa := range want {
		payload := Payload{DayGanZhi: "庚" + dayZhi}
		fact, ok := shenShaFact(payload)
		if !ok {
			t.Fatalf("庚%s日应能取到神煞", dayZhi)
		}
		if !strings.Contains(fact.Value, "驿马在"+yiMa) {
			t.Errorf("庚%s日驿马应为%s，实际：%s", dayZhi, yiMa, fact.Value)
		}
	}
}

func TestShenShaFactSkipsBadDay(t *testing.T) {
	if _, ok := shenShaFact(Payload{DayGanZhi: "酉"}); ok {
		t.Fatal("日干支不完整时不应生成神煞事实")
	}
}
