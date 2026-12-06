package ai

import (
	"strings"
	"testing"

	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

func liuYaoRoleFixture() schema.Chart {
	return schema.Chart{
		Method: schema.MethodLiuYao,
		Facts: []schema.Fact{
			{Key: "liuyao.gua", Label: "本卦", Value: "泽火革（坎宫·六世，宫五行水）", Weight: schema.WeightCore},
			{Key: "liuyao.changed_gua", Label: "变卦", Value: "泽雷随（震宫）", Weight: schema.WeightCore},
			{Key: "liuyao.shi_ying", Label: "世应", Value: "世在四爻（丁亥水·兄弟）；应在初爻（己卯木·子孙）", Weight: schema.WeightCore},
			{Key: "liuyao.calendar", Label: "月建日辰", Value: "月建己亥，日辰甲辰", Weight: schema.WeightCore},
			{Key: "liuyao.xunkong", Label: "旬空", Value: "寅、卯", Weight: schema.WeightCore},
			{Key: "liuyao.use_shen", Label: "用神", Value: "主用神：父母；用神爻位：父母在三爻、上爻；取法：考试父母为用（规则 YS-03）", Weight: schema.WeightCore},
			{Key: "liuyao.line.1", Label: "初爻", Value: "老阳｜己卯木｜子孙｜勾陈｜动｜旬空", Weight: schema.WeightCore},
			{Key: "liuyao.line.3", Label: "三爻", Value: "老阴｜丁丑土｜父母｜腾蛇｜动｜旺", Weight: schema.WeightCore},
			{Key: "liuyao.line.4", Label: "四爻", Value: "少阳｜丁亥水｜兄弟｜白虎｜静｜世", Weight: schema.WeightNormal},
			{Key: "liuyao.line.6", Label: "上爻", Value: "少阳｜壬戌土｜父母｜玄武｜静", Weight: schema.WeightNormal},
		},
	}
}

func TestAuditLiuYaoRelationChecksAcceptGrounded(t *testing.T) {
	text := `月建己亥，日辰甲辰，旬空寅卯。用神父母在三爻、上爻，三爻父母为旺，初爻旬空。世在四爻，应在初爻。`
	if issues := AuditFollowup(text, liuYaoRoleFixture()); len(issues) > 0 {
		t.Fatalf("合规的六爻关系描述不应被拦截: %v", issues)
	}
}

func TestAuditLiuYaoRelationChecksRejectWrongFacts(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"月建写错", "月建甲子，日辰甲辰。"},
		{"日辰写错", "月建己亥，日辰乙丑。"},
		{"旬空写错", "旬空午未。"},
		{"用神爻位写错", "用神在初爻。"},
		{"旺衰写错", "三爻父母为休。"},
		{"月破写错", "初爻为月破。"},
		{"变卦写成本卦", "变卦为泽火革。"},
		{"静卦写成有动", "六爻皆静，没有动爻。"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if issues := AuditFollowup(tc.text, liuYaoRoleFixture()); len(issues) == 0 {
				t.Fatal("关系型事实写错时应被拦截")
			}
		})
	}
}

func daLiuRenRoleFixture() schema.Chart {
	return schema.Chart{
		Method: schema.MethodDaLiuRen,
		Facts: []schema.Fact{
			{Key: "daliuren.month_general", Label: "月将", Value: "寅将功曹（小雪后）", Weight: schema.WeightCore},
			{Key: "daliuren.day", Label: "日干支", Value: "乙巳", Weight: schema.WeightCore},
			{Key: "daliuren.hour", Label: "占时", Value: "酉时", Weight: schema.WeightCore},
			{Key: "daliuren.sike", Label: "四课", Value: "1课辰上酉（下生上）；2课酉上寅（下贼上）；3课巳上戌（下生上）；4课戌上卯（上克下）", Weight: schema.WeightCore},
			{Key: "daliuren.sike.1", Label: "第1课", Value: "辰上酉 · 下生上", Weight: schema.WeightNormal},
			{Key: "daliuren.sike.2", Label: "第2课", Value: "酉上寅 · 下贼上", Weight: schema.WeightNormal},
			{Key: "daliuren.sike.3", Label: "第3课", Value: "巳上戌 · 下生上", Weight: schema.WeightNormal},
			{Key: "daliuren.sike.4", Label: "第4课", Value: "戌上卯 · 上克下", Weight: schema.WeightNormal},
			{Key: "daliuren.sanchuan", Label: "三传", Value: "初传寅（寅宫，妻财，贵人） → 中传未（未宫，父母，六合） → 末传子（子宫，父母，白虎）", Weight: schema.WeightCore},
			{Key: "daliuren.keti", Label: "课体", Value: "贼克 · 重审", Weight: schema.WeightCore},
			{Key: "daliuren.chuan.1", Label: "初传", Value: "寅（寅宫）· 妻财 · 贵人", Weight: schema.WeightCore},
			{Key: "daliuren.chuan.2", Label: "中传", Value: "未（未宫）· 父母 · 六合", Weight: schema.WeightCore},
			{Key: "daliuren.chuan.3", Label: "末传", Value: "子（子宫）· 父母 · 白虎", Weight: schema.WeightCore},
			{Key: "daliuren.palace.1", Label: "地盘寅", Value: "天盘寅 · 妻财 · 贵人", Weight: schema.WeightNormal},
			{Key: "daliuren.palace.2", Label: "地盘未", Value: "天盘未 · 父母 · 六合", Weight: schema.WeightNormal},
			{Key: "daliuren.palace.3", Label: "地盘子", Value: "天盘子 · 父母 · 白虎", Weight: schema.WeightNormal},
			{Key: "daliuren.palace.4", Label: "地盘丑", Value: "天盘酉 · 官鬼 · 螣蛇", Weight: schema.WeightNormal},
		},
	}
}

func TestAuditDaLiuRenRelationChecks(t *testing.T) {
	ok := `初传寅，中传未，末传子；三传寅→未→子；课体为贼克，贵人临寅；第一课下生上。`
	if issues := AuditFollowup(ok, daLiuRenRoleFixture()); len(issues) > 0 {
		t.Fatalf("合规的大六壬关系描述不应被拦截: %v", issues)
	}

	bad := []struct {
		name string
		text string
	}{
		{"初传写错", "初传卯，中传未，末传子。"},
		{"三传顺序写反", "三传寅→子→未。"},
		{"课体写错", "课体为涉害。"},
		{"天将临宫写错", "贵人临丑。"},
		{"天将所乘写错", "贵人乘酉。"},
		{"四课关系写错", "第一课上克下。"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			if issues := AuditFollowup(tc.text, daLiuRenRoleFixture()); len(issues) == 0 {
				t.Fatal("关系型事实写错时应被拦截")
			}
		})
	}
}

func ziWeiRoleFixture() schema.Chart {
	return schema.Chart{
		Method: schema.MethodZiWei,
		Facts: []schema.Fact{
			{Key: "ziwei.ming_gong", Label: "命宫", Value: "命宫在子宫（丙子）· 主星 破军", Weight: schema.WeightCore},
			{Key: "ziwei.shen_gong", Label: "身宫", Value: "身宫在戌宫（庚戌）· 主星 无", Weight: schema.WeightCore},
			{Key: "ziwei.wu_xing_ju", Label: "五行局", Value: "火六局", Weight: schema.WeightCore},
			{Key: "ziwei.sihua", Label: "生年四化", Value: "太阳化禄、武曲化权、天同化科、太阴化忌", Weight: schema.WeightCore},
			{Key: "ziwei.daxian", Label: "大限起运", Value: "命宫起，6—15岁；命宫", Weight: schema.WeightCore},
			{Key: "ziwei.palace.0", Label: "命宫", Value: "子宫 · 丙子 · 主星 破军 · 辅星 左辅 · 大限6—15", Weight: schema.WeightNormal},
			{Key: "ziwei.palace.1", Label: "兄弟宫", Value: "丑宫 · 丁丑 · 主星 无 · 辅星 无 · 大限16—25", Weight: schema.WeightNormal},
			{Key: "ziwei.palace.2", Label: "夫妻宫", Value: "寅宫 · 戊寅 · 主星 紫微、天机、武曲 · 辅星 右弼 · 大限26—35", Weight: schema.WeightNormal},
		},
	}
}

func TestAuditZiWeiRelationChecks(t *testing.T) {
	ok := `命宫在子宫，身宫在戌宫，五行局为火六局；破军在子宫，紫微在寅宫，天机与紫微同宫，武曲化权在寅宫。`
	if issues := AuditFollowup(ok, ziWeiRoleFixture()); len(issues) > 0 {
		t.Fatalf("合规的紫微关系描述不应被拦截: %v", issues)
	}

	bad := []struct {
		name string
		text string
	}{
		{"星曜落宫写错", "破军在丑宫。"},
		{"命宫写错", "命宫在丑宫。"},
		{"五行局写错", "五行局为水二局。"},
		{"紫微落宫写错", "紫微在子宫。"},
		{"同宫写错", "紫微与破军同宫。"},
		{"四化落宫写错", "武曲化权在子宫。"},
		{"大限区间写错", "大限20—29岁。"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			if issues := AuditFollowup(tc.text, ziWeiRoleFixture()); len(issues) == 0 {
				t.Fatal("关系型事实写错时应被拦截")
			}
		})
	}
}

func qiMenRoleFixture() schema.Chart {
	return schema.Chart{
		Method: schema.MethodQiMen,
		Facts: []schema.Fact{
			{Key: "qimen.ju", Label: "起局", Value: "阴遁2局 · 小雪 · 下元", Weight: schema.WeightCore},
			{Key: "qimen.zhifu", Label: "值符", Value: "天英落震三宫", Weight: schema.WeightCore},
			{Key: "qimen.zhishi", Label: "值使", Value: "景门落艮八宫", Weight: schema.WeightCore},
			{Key: "qimen.kong", Label: "时空亡", Value: "午、未", Weight: schema.WeightCore},
			{Key: "qimen.horse", Label: "马星", Value: "亥在乾六宫", Weight: schema.WeightNormal},
			{Key: "qimen.palace.1", Label: "坎一宫", Value: "天盘乙 / 地盘己 · 天冲 · 杜门 · 太阴", Weight: schema.WeightNormal},
			{Key: "qimen.palace.3", Label: "震三宫", Value: "天盘庚 / 地盘乙 · 天英 · 死门 · 值符", Weight: schema.WeightNormal},
			{Key: "qimen.palace.6", Label: "乾六宫", Value: "天盘辛 / 地盘癸 · 天任 · 伤门 · 六合 · 马", Weight: schema.WeightNormal},
			{Key: "qimen.palace.8", Label: "艮八宫", Value: "天盘丙 / 地盘庚 · 天蓬 · 景门 · 九天", Weight: schema.WeightNormal},
			{Key: "qimen.menpo", Label: "门迫", Value: "震三宫·死门", Weight: schema.WeightNormal},
		},
	}
}

func TestAuditQiMenRelationChecks(t *testing.T) {
	ok := `阴遁2局；值符天英落震三宫，值使景门落艮八宫；天冲在坎一宫，杜门在坎一宫，太阴在坎一宫；马星在乾六宫，空亡午未；乙加己在坎一宫。`
	if issues := AuditFollowup(ok, qiMenRoleFixture()); len(issues) > 0 {
		t.Fatalf("合规的奇门关系描述不应被拦截: %v", issues)
	}

	bad := []struct {
		name string
		text string
	}{
		{"星曜落宫写错", "天英落坎一宫。"},
		{"八门落宫写错", "景门落坎一宫。"},
		{"八神落宫写错", "太阴落艮八宫。"},
		{"值符落宫写错", "值符落艮八宫。"},
		{"局数写错", "阴遁9局。"},
		{"马星写错", "马星在坎一宫。"},
		{"空亡写错", "空亡子丑。"},
		{"门迫写错", "坎一宫门迫。"},
		{"十干克应越界", "乙加辛。"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			if issues := AuditFollowup(tc.text, qiMenRoleFixture()); len(issues) == 0 {
				t.Fatal("关系型事实写错时应被拦截")
			}
		})
	}
}

func TestAuditXiaoLiuRenRelationChecks(t *testing.T) {
	chart := xiaoLiuRenFixture()
	ok := `月宫赤口，日宫赤口，时落大安，落宫大安。`
	if issues := AuditFollowup(ok, chart); len(issues) > 0 {
		t.Fatalf("合规的小六壬关系描述不应被拦截: %v", issues)
	}
	for _, text := range []string{"月宫留连。", "日宫速喜。", "时落小吉。", "落宫赤口。"} {
		if issues := AuditFollowup(text, chart); len(issues) == 0 {
			t.Fatalf("%q 与盘面不符，应被拦截", text)
		}
	}
}

func TestAuditMeiHuaRelationChecks(t *testing.T) {
	chart := meiHuaFixture()
	chart.Facts = append(chart.Facts,
		schema.Fact{Key: "meihua.relation", Label: "体用关系", Value: "用生体", Weight: schema.WeightCore},
		schema.Fact{Key: "meihua.changed", Label: "变卦关系", Value: "变生体", Weight: schema.WeightNormal},
	)
	ok := `本卦火雷噬嗑，互卦水山蹇，变卦火地晋；体卦离，用卦震，用生体，变生体。第1爻动。`
	if issues := AuditFollowup(ok, chart); len(issues) > 0 {
		t.Fatalf("合规的梅花关系描述不应被拦截: %v", issues)
	}
	bad := []struct {
		name string
		text string
	}{
		{"互卦写错", "互卦为火地晋。"},
		{"体卦写反", "体卦震，用卦离。"},
		{"动爻写错", "第3爻动。"},
		{"体用关系写错", "体克用。"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			if issues := AuditFollowup(tc.text, chart); len(issues) == 0 {
				t.Fatal("关系型事实写错时应被拦截")
			}
		})
	}
	if joined := strings.Join(AuditFollowup("体卦震，用卦离。", chart), "；"); !strings.Contains(joined, "体卦") {
		t.Fatalf("体用写反应明确指出体卦错误: %s", joined)
	}
}
