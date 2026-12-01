package ai

import (
	"strings"
	"testing"

	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

func auditFixture() schema.Chart {
	return schema.Chart{
		Method: schema.MethodLiuYao,
		Facts: []schema.Fact{
			{Key: "liuyao.gua", Label: "本卦", Value: "泽火革（坎宫·六世，宫五行水）", Weight: schema.WeightCore},
			{Key: "liuyao.changed_gua", Label: "变卦", Value: "泽雷随（震宫）", Weight: schema.WeightCore},
			{Key: "liuyao.shi_ying", Label: "世应", Value: "世在四爻（丁亥水·兄弟）；应在初爻（己卯木·子孙）", Weight: schema.WeightCore},
			{Key: "liuyao.calendar", Label: "月建日辰", Value: "月建己亥，日辰甲辰", Weight: schema.WeightCore},
			{Key: "liuyao.xunkong", Label: "旬空", Value: "寅、卯", Weight: schema.WeightCore},
			{Key: "liuyao.line.1", Label: "初爻", Value: "老阳｜己卯木｜子孙｜勾陈｜动", Weight: schema.WeightCore},
			{Key: "liuyao.line.3", Label: "三爻", Value: "老阴｜丁丑土｜父母｜腾蛇｜动", Weight: schema.WeightCore},
			{Key: "liuyao.line.4", Label: "四爻", Value: "少阳｜丁亥水｜兄弟｜白虎｜静｜世", Weight: schema.WeightNormal},
		},
	}
}

func TestAuditFollowupAcceptsNoHeadings(t *testing.T) {
	text := `应期先看寅、卯出空，再看初爻子孙与三爻父母的动变是否落地。因为初爻子孙发动，所以这件事不是完全没有推动；但世爻在四爻，仍要看自身能否承接。本月内可先观察，不把日期说死。`
	if issues := AuditFollowup(text, auditFixture()); len(issues) > 0 {
		t.Fatalf("不带四段标题的合规追问不应被拦截: %v", issues)
	}
}

func TestAuditFollowupStillChecksFacts(t *testing.T) {
	text := `因为四爻发动，所以事情会马上变化。`
	if issues := AuditFollowup(text, auditFixture()); len(issues) == 0 {
		t.Fatal("追问把静爻说成动爻时应被拦截")
	}
}

func TestAuditFollowupAllowsSurnameTopicWithoutRepeatingSurname(t *testing.T) {
	chart := auditFixture()
	chart.Facts = append(chart.Facts, schema.Fact{
		Key:    "liuyao.surname",
		Label:  "姓氏候选",
		Value:  "常见姓氏候选：李、王、张、刘；兔对应卯，候选姓氏：柳",
		Weight: schema.WeightCore,
	})
	text := `应期先看寅、卯出空，再看初爻子孙的动变。这张盘只能说明姓氏取象的一个方向，不适合直接断死。`
	if issues := AuditFollowup(text, chart); len(issues) > 0 {
		t.Fatalf("追问没有重新断姓时，不应强制重复姓氏候选: %v", issues)
	}
}

func TestAuditReadingAcceptsGroundedReading(t *testing.T) {
	text := `## 盘面要点
本卦泽火革，变卦泽雷随。世在四爻，应在初爻；月建己亥、日辰甲辰，旬空寅、卯。初爻子孙发动，三爻父母发动。

## 断语
因为初爻子孙在月建亥水与日辰甲辰之间受制，所以先看它是否能承担所问之事；三爻父母发动，说明事情有推动，但仍需看世爻能否承接。
因为世爻兄弟在四爻，得月建亥水同类相助，所以自身并非全无支撑，只是不宜把判断落在单一的吉凶词上。

## 应期与走向
先等寅、卯出空，再看初爻与三爻的动变是否落地；本月内可先观察，不把日期说死。

## 建议
先把问题收窄到一件可验证的事，再看初爻与三爻的动变。
记录这次起卦的时间与铜钱结果，方便回看。`

	issues := AuditReading(text, auditFixture())
	if len(issues) > 0 {
		t.Fatalf("合规解读不应被拦截: %v", issues)
	}
}

func TestAuditReadingRejectsUngroundedReadings(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{
			name: "缺少四段",
			text: "## 盘面要点\n本卦泽火革。\n## 断语\n因为世爻在四爻，所以先观察。\n## 应期与走向\n本月内观察。",
			want: "## 建议",
		},
		{
			name: "事实之外的卦名",
			text: "## 盘面要点\n本卦泽火革。\n## 断语\n因为变卦是水火既济，所以事情会转顺。\n## 应期与走向\n本月内观察。\n## 建议\n先观察。",
			want: "水火既济",
		},
		{
			name: "静爻说成动爻",
			text: "## 盘面要点\n本卦泽火革。\n## 断语\n因为四爻发动，所以事情会变化。\n## 应期与走向\n本月内观察。\n## 建议\n先观察。",
			want: "四爻",
		},
		{
			name: "六亲安错爻位",
			text: "## 盘面要点\n本卦泽火革。\n## 断语\n因为官鬼在初爻，所以压力来自下方。\n## 应期与走向\n本月内观察。\n## 建议\n先观察。",
			want: "初爻",
		},
		{
			name: "世应安错",
			text: "## 盘面要点\n本卦泽火革。\n## 断语\n因为世在二爻，所以先看自身。\n## 应期与走向\n本月内观察。\n## 建议\n先观察。",
			want: "世爻",
		},
		{
			name: "绝对化承诺",
			text: "## 盘面要点\n本卦泽火革。\n## 断语\n这次必成，不用担心。\n## 应期与走向\n本月内观察。\n## 建议\n先观察。",
			want: "必成",
		},
		{
			name: "事实之外的干支",
			text: "## 盘面要点\n本卦泽火革。\n## 断语\n因为现在是丙午月，所以火旺。\n## 应期与走向\n本月内观察。\n## 建议\n先观察。",
			want: "丙午",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			issues := AuditReading(tc.text, auditFixture())
			if len(issues) == 0 {
				t.Fatal("应该拦截，但没有拦截")
			}
			joined := strings.Join(issues, "；")
			if !strings.Contains(joined, tc.want) {
				t.Fatalf("拦截原因应包含 %q，实际为 %s", tc.want, joined)
			}
		})
	}
}

func TestAuditReadingAllowsUncertainty(t *testing.T) {
	text := `## 盘面要点
本卦泽火革，变卦泽雷随。世在四爻，应在初爻。

## 断语
因为盘面只列出这些事实，所以不能判断事情必成，也不能说必败；只能先看世爻与用神关系。

## 应期与走向
盘面不足以稳妥推出应期。

## 建议
先观察，再决定下一步。`
	if issues := AuditReading(text, auditFixture()); len(issues) > 0 {
		t.Fatalf("不确定表述不应被误拦: %v", issues)
	}
}

func TestAppendAuditReminderKeepsOriginalMessages(t *testing.T) {
	messages := []Message{{Role: "system", Content: "角色"}, {Role: "user", Content: "问题"}}
	out := AppendAuditReminder(messages, []string{"出现盘面事实之外的干支：甲寅"})
	if len(out) != len(messages)+1 {
		t.Fatalf("提醒后消息数 = %d，期望 %d", len(out), len(messages)+1)
	}
	if out[0] != messages[0] || out[1] != messages[1] {
		t.Fatal("追加提醒不应改写原消息")
	}
	if !strings.Contains(out[2].Content, "甲寅") || !strings.Contains(out[2].Content, "重写") {
		t.Fatalf("提醒应包含具体越界项与重写要求，实际为 %s", out[2].Content)
	}
}

func TestAuditReadingChecksLineLiuShen(t *testing.T) {
	good := `## 盘面要点
本卦泽火革，变卦泽雷随。初爻子孙勾陈，三爻父母腾蛇，四爻兄弟白虎。

## 断语
因为初爻子孙勾陈受月建生扶，所以下方有推动；世爻在四爻白虎，压力落在自身。

## 应期与走向
本月内观察。

## 建议
先观察。`
	if issues := AuditReading(good, auditFixture()); len(issues) > 0 {
		t.Fatalf("六神与爻位一致时不应被拦截: %v", issues)
	}

	bad := strings.Replace(good, "初爻子孙勾陈", "初爻子孙白虎", 1)
	issues := AuditReading(bad, auditFixture())
	if len(issues) == 0 {
		t.Fatal("六神安错爻位时应被拦截")
	}
	if joined := strings.Join(issues, "；"); !strings.Contains(joined, "六神") {
		t.Fatalf("拦截原因应指向六神，实际为 %s", joined)
	}
}

func TestAuditReadingChecksUseShen(t *testing.T) {
	chart := auditFixture()
	chart.Facts = append(chart.Facts, schema.Fact{
		Key:    "liuyao.use_shen",
		Label:  "用神",
		Value:  "主用神：妻财；次用神：子孙；忌神：兄弟；取法：求财以妻财为用（规则 YS-01）",
		Weight: schema.WeightCore,
	})
	text := `## 盘面要点
本卦泽火革，变卦泽雷随。

## 断语
以官鬼为用神，因为官鬼在三爻，所以压力来自工作。

## 应期与走向
本月内观察。

## 建议
先观察。`
	issues := AuditReading(text, chart)
	if len(issues) == 0 {
		t.Fatal("用神与规则不一致，应拦截")
	}
	if joined := strings.Join(issues, "；"); !strings.Contains(joined, "妻财") {
		t.Fatalf("拦截原因应指出规则用神为妻财: %s", joined)
	}
}

func TestAuditReadingRejectsHardUseShenWhenGenderUnknown(t *testing.T) {
	chart := auditFixture()
	chart.Facts = append(chart.Facts, schema.Fact{
		Key:    "liuyao.use_shen",
		Label:  "用神",
		Value:  "主用神：男占妻财 / 女占官鬼；待确认：求测者性别",
		Weight: schema.WeightCore,
	})
	text := `## 盘面要点
本卦泽火革，变卦泽雷随。

## 断语
以妻财为用神，因为妻财在三爻，所以对方仍然在意。

## 应期与走向
本月内观察。

## 建议
先观察。`
	issues := AuditReading(text, chart)
	if len(issues) == 0 {
		t.Fatal("性别未确认时硬取妻财，应拦截")
	}
	if joined := strings.Join(issues, "；"); !strings.Contains(joined, "待确认") {
		t.Fatalf("拦截原因应指出用神待确认: %s", joined)
	}
}

func TestAuditReadingAllowsDualGenderUseShen(t *testing.T) {
	chart := auditFixture()
	chart.Facts = append(chart.Facts, schema.Fact{
		Key:    "liuyao.use_shen",
		Label:  "用神",
		Value:  "主用神：男占妻财 / 女占官鬼；待确认：求测者性别",
		Weight: schema.WeightCore,
	})
	text := `## 盘面要点
本卦泽火革，变卦泽雷随。

## 断语
男占以妻财为用神，女占以官鬼为用神；性别未确认前不合并断。

## 应期与走向
本月内观察。

## 建议
先确认求测者性别，再继续。`
	if issues := AuditReading(text, chart); len(issues) > 0 {
		t.Fatalf("并列说明两种取法不应被误拦: %v", issues)
	}
}

func surnameFixture() schema.Chart {
	chart := auditFixture()
	chart.Facts = append(chart.Facts,
		schema.Fact{
			Key:    "liuyao.use_shen",
			Label:  "用神",
			Value:  "主用神：世爻；次用神：应爻；取法：测自身姓氏以世爻为主（规则 YS-10）",
			Weight: schema.WeightCore,
		},
		schema.Fact{
			Key:    "liuyao.surname",
			Label:  "姓氏候选",
			Value:  "常见姓氏候选：牛（四爻·丑牛）、朱（三爻·亥猪）、姬（上爻·酉鸡）；非姓线索：兔（初爻·卯兔），只能提示生肖，不能当姓",
			Weight: schema.WeightCore,
		},
	)
	return chart
}

func TestAuditReadingAllowsRealSurname(t *testing.T) {
	chart := surnameFixture()
	text := `## 盘面要点
本卦泽火革，变卦泽雷随；世在四爻，应在初爻。

## 断语
你的姓氏候选是牛，对应世爻四爻丑牛，丑牛是真实姓氏；应爻卯兔只作生肖线索，不能直接当姓。

## 应期与走向
本月内观察。

## 建议
先核对姓氏候选，再结合实际信息判断。`
	if issues := AuditReading(text, chart); len(issues) > 0 {
		t.Fatalf("给出真实姓氏不应被拦截: %v", issues)
	}
}

func TestAuditReadingAllowsSurnamePointing(t *testing.T) {
	chart := surnameFixture()
	text := `## 盘面要点
测自身姓氏，主用神为世爻，落在四爻丑牛；应爻初爻卯兔旬空。

## 断语
你的姓氏指向「牛」。因为测自身姓氏以世爻为主，世爻四爻丑土对应生肖牛，姓氏候选中的牛姓正落在此爻。应爻卯兔只作线索，不能直接当姓。

## 应期与走向
姓氏为既定之事，不涉应期吉凶。

## 建议
以牛为姓自行核对；若不符，可补充线索再起一卦。`
	if issues := AuditReading(text, chart); len(issues) > 0 {
		t.Fatalf("姓氏指向真实候选不应被拦截: %v", issues)
	}
}

func TestAuditReadingRejectsAnimalAsSurname(t *testing.T) {
	chart := surnameFixture()
	text := `## 盘面要点
本卦泽火革，变卦泽雷随；世在四爻，应在初爻。

## 断语
你的姓氏是兔，因为应爻初爻己卯木就是卯兔。

## 应期与走向
本月内观察。

## 建议
先观察。`
	issues := AuditReading(text, chart)
	if len(issues) == 0 {
		t.Fatal("把生肖动物当姓氏，应拦截")
	}
	if joined := strings.Join(issues, "；"); !strings.Contains(joined, "兔") {
		t.Fatalf("拦截原因应指出兔不是姓氏候选: %s", joined)
	}
}

func TestAuditReadingRequiresSurnameCandidate(t *testing.T) {
	chart := surnameFixture()
	text := `## 盘面要点
本卦泽火革，变卦泽雷随；世在四爻，应在初爻。

## 断语
应爻卯兔是生肖线索，但不直接等于姓氏。

## 应期与走向
本月内观察。

## 建议
先观察。`
	issues := AuditReading(text, chart)
	if len(issues) == 0 {
		t.Fatal("测姓类没有给出真实姓氏候选，应拦截")
	}
	if joined := strings.Join(issues, "；"); !strings.Contains(joined, "真实姓氏") {
		t.Fatalf("拦截原因应指出缺少真实姓氏: %s", joined)
	}
}

func TestAuditZiWeiAllowsStarSuffixBeforeSihua(t *testing.T) {
	facts := []schema.Fact{
		{Key: "sihua", Label: "生年四化", Value: "武曲化权", Weight: schema.WeightCore},
		{Key: "palace.ming", Label: "命宫", Value: "子 · 破军", Weight: schema.WeightCore},
	}
	text := "命宫破军坐守，武曲星化权落在夫妻宫。"
	if issues := auditZiWeiTerms(text, facts); len(issues) > 0 {
		t.Fatalf("武曲星化权 不应被误判: %v", issues)
	}
}
