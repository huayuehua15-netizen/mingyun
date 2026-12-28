package ai

import (
	"strings"
	"testing"

	"github.com/huayuehua15-netizen/mingyun/paipan/bazi"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

// baziTestChart 造一张命主为壬水、行木运的盘：大运表含 甲子，流年表含丙午。
func baziTestChart() schema.Chart {
	facts := []schema.Fact{
		{Key: "bazi.day_master", Label: "日主", Value: "壬（日干，五行属水，阳干）", Weight: schema.WeightCore},
		{Key: "bazi.pillars", Label: "四柱", Value: "年柱甲子 · 月柱丙寅 · 日柱壬子 · 时柱庚子", Weight: schema.WeightCore},
		{Key: "bazi.strength", Label: "日主强弱", Value: "综合信号档位：身强（得令true……）。", Weight: schema.WeightCore},
		{Key: "bazi.dayun", Label: "大运", Value: "1—10岁甲子（1990—1999，干比肩、支本气伤官） → 11—20岁乙丑（2000—2009，干劫财、支本气正官）", Weight: schema.WeightCore},
		{Key: "bazi.liunian", Label: "流年", Value: "按立春界定，查询时刻处于丙午年。流年干丙对于日主为偏财。", Weight: schema.WeightCore},
	}
	return schema.Chart{Method: schema.MethodBazi, Facts: facts}
}

const baziHead = "## 盘面要点\n四柱如列。\n## 断语\n"
const baziTail = "\n## 应期与走向\n待运。\n## 建议\n待定。\n"

// reading 用给定「断语」段正文拼出完整四段，令标题检查不干扰内容断言。
func reading(duanyu string) string { return baziHead + duanyu + baziTail }

func TestAuditBaziShiShenConsistency(t *testing.T) {
	chart := baziTestChart()
	// 壬水日主：甲=食神、子本气癸=劫财、丙=偏财。
	ok := reading("甲子是食神坐劫财，配合丙午偏财年，泄秀生财。走乙丑运后趋稳。")
	if issues := AuditReading(ok, chart); hasBaziShiShenIssue(issues) {
		t.Fatalf("合规十神标注被误拦：%v", issues)
	}
	bad := reading("甲子是正官坐地，威力颇大。")
	if issues := AuditReading(bad, chart); !hasBaziShiShenIssue(issues) {
		t.Fatalf("甲对壬不是正官，应被拦截，issues=%v", issues)
	}
}

func TestAuditBaziStrengthTierContradiction(t *testing.T) {
	chart := baziTestChart() // 盘面档位=身强
	if issues := AuditReading(reading("此造身弱，宜印比帮扶。"), chart); !containsIssue(issues, "强弱档位与盘面矛盾") {
		t.Fatalf("身弱断言应拦（盘面身强），issues=%v", issues)
	}
	if issues := AuditReading(reading("此造身强，宜克泄耗。"), chart); containsIssue(issues, "强弱档位与盘面矛盾") {
		t.Fatalf("身强与盘面一致不应拦：%v", issues)
	}
}

func TestAuditBaziDayunBoundary(t *testing.T) {
	chart := baziTestChart()
	body := "明年起换挡明显。"
	base := baziHead + body + "\n## 应期与走向\n明年起走癸酉运。\n## 建议\n待定。\n"
	if issues := AuditReading(base, chart); !containsIssue(issues, "大运/流年越界") {
		t.Fatalf("癸酉不在大运表应拦，issues=%v", issues)
	}
	ok := baziHead + body + "\n## 应期与走向\n眼下正走乙丑运。\n## 建议\n待定。\n"
	if issues := AuditReading(ok, chart); containsIssue(issues, "大运/流年越界") {
		t.Fatalf("乙丑在大运表不应拦：%v", issues)
	}
}

func TestAuditBaziShenshaBoundary(t *testing.T) {
	chart := baziTestChart() // facts 无桃花
	if issues := AuditReading(reading("命带桃花，人缘极佳。"), chart); !containsIssue(issues, "出现盘面事实之外的神煞") {
		t.Fatalf("盘面未列桃花应拦，issues=%v", issues)
	}
}

func TestBaziShiShenPublicHelpers(t *testing.T) {
	if got := bazi.ShiShenFor("壬", "甲"); got != "食神" {
		t.Errorf("壬见甲应为食神，实为 %s", got)
	}
	if got := bazi.BranchPrimaryGan("子"); got != "癸" {
		t.Errorf("子本气应为癸，实为 %s", got)
	}
	if got := bazi.ShiShenFor("壬", "癸"); got != "劫财" {
		t.Errorf("壬见癸应为劫财，实为 %s", got)
	}
}

func hasBaziShiShenIssue(issues []string) bool {
	return containsIssue(issues, "十神标注与日主不符")
}

func containsIssue(issues []string, sub string) bool {
	for _, s := range issues {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
