package liuyao

import (
	"strings"
	"testing"
)

func TestYingQiFact(t *testing.T) {
	cal := testCal(t)
	chart, err := Cast(Input{
		Mode:     ModeManual,
		Lines:    []LineKind{YoungYin, YoungYang, OldYang, YoungYin, YoungYang, YoungYin},
		Question: "这次考试能否通过",
	}, cal)
	if err != nil {
		t.Fatalf("起卦失败: %v", err)
	}

	var got string
	for _, f := range chart.Facts {
		if f.Label == "应期参考" {
			got = f.Value
			break
		}
	}
	if got == "" {
		t.Fatalf("缺少应期参考事实：%+v", chart.Facts)
	}
	for _, want := range []string{"自日辰", "值", "冲", "合", "出空"} {
		if !strings.Contains(got, want) {
			t.Fatalf("应期参考缺少 %q：%s", want, got)
		}
	}
}

func TestYingQiFactSkipsWithoutUseShen(t *testing.T) {
	fact, ok := yingQiFact(Payload{DayGanZhi: "己酉", XunKong: [2]string{"寅", "卯"}})
	if ok {
		t.Fatalf("没有用神时不应产出应期参考：%+v", fact)
	}
}

// 两个主用神分别落在同一爻位的明现与伏神时，不能因爻位相同把伏神那条应期吞掉。
func TestYingQiFactKeepsFuShenAtSamePosition(t *testing.T) {
	p := Payload{
		DayGanZhi: "甲子",
		XunKong:   [2]string{"戌", "亥"},
		Lines:     []LinePayload{{Position: 3, Zhi: "子"}},
		UseShen: &UseShenPlan{
			Primary: []string{"妻财", "官鬼"},
			Candidates: []UseShenCandidate{
				{Name: "妻财", Positions: []int{3}},
				{Name: "官鬼", FuPositions: []int{3}},
			},
		},
	}
	fact, ok := yingQiFact(p)
	if !ok {
		t.Fatal("应产出应期参考")
	}
	if !strings.Contains(fact.Value, "用神妻财在三爻") || !strings.Contains(fact.Value, "用神官鬼伏于三爻下") {
		t.Fatalf("应期参考漏掉同爻位的伏神：%s", fact.Value)
	}
}

func TestBranchOffsets(t *testing.T) {
	if got := branchOffset('酉', '申'); got != 11 {
		t.Fatalf("酉到申 = %d，期望 11", got)
	}
	if got := branchOffset('酉', '酉'); got != 0 {
		t.Fatalf("酉到酉 = %d，期望 0", got)
	}
	if got := branchOffset('酉', '辰'); got != 7 {
		t.Fatalf("酉到辰 = %d，期望 7", got)
	}
}
