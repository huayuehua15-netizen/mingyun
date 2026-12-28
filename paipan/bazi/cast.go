package bazi

import (
	"fmt"
	"strings"
	"time"

	"github.com/huayuehua15-netizen/mingyun/paipan/calendar"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

// Cast 排一张八字盘。
//
// birth 由 ParseBirth 归一化；cal 必须是按 birth.SolarTime 构建的历法上下文
// （晚子时用子正口径，与 ziwei 起盘同一约束）。
func Cast(in Input, birth Birth, cal calendar.Context) (schema.Chart, error) {
	gender, err := normalizeGender(in.Gender)
	if err != nil {
		return schema.Chart{}, err
	}
	if !cal.Day.Valid() {
		return schema.Chart{}, fmt.Errorf("历法上下文缺少日柱，无法定日主")
	}

	dayGan := cal.Day.Gan
	labels := [4]string{"年柱", "月柱", "日柱", "时柱"}
	gz := [4]calendar.GanZhi{cal.Year, cal.Month, cal.Day, cal.Hour}

	p := Payload{
		Question:        in.Question,
		Gender:          gender,
		CalendarType:    orDefault(in.CalendarType, "solar"),
		BirthDate:       in.BirthDate,
		BirthTime:       in.BirthTime,
		LunarDate:       birth.LunarDate,
		SolarDate:       birth.SolarTime.Format("2006-01-02 15:04"),
		TrueSolarUsed:   birth.TrueSolarUsed,
		DayMaster:       dayGan.String(),
		DayMasterWuXing: dayGan.WuXing().String(),
	}

	for i, g := range gz {
		primary := cangGanTable[g.Zhi][0]
		p.Pillars[i] = Pillar{
			Label:      labels[i],
			Gan:        g.Gan.String(),
			Zhi:        g.Zhi.String(),
			GanZhi:     g.String(),
			GanShiShen: shiShen(dayGan, g.Gan),
			ZhiShiShen: shiShen(dayGan, primary.gan),
			NaYin:      calendar.NaYin(g),
			DiShi:      diShi(dayGan, g.Zhi),
		}
		if i == 2 {
			p.Pillars[i].GanShiShen = "日主"
		}
		for _, cg := range cangGanTable[g.Zhi] {
			p.Pillars[i].CangGan = append(p.Pillars[i].CangGan, CangGan{
				Gan:     cg.gan.String(),
				WuXing:  cg.gan.WuXing().String(),
				ShiShen: shiShen(dayGan, cg.gan),
				Tier:    cg.tier,
			})
		}
	}

	p.WuXingCount = wuXingCount(gz)
	p.Strength = analyzeStrength(dayGan, gz)
	p.GeJu = analyzeGeJu(dayGan, gz, p.Pillars)
	p.YongShen = analyzeYongShen(dayGan, gz, p.Strength)

	// 胎元：月干进一位、月支进三位（《三命通会》通行公式）。
	p.TaiYuan = calendar.GanZhi{
		Gan: calendar.Gan(calendar.Mod(int(cal.Month.Gan)+1, 10)),
		Zhi: calendar.Zhi(calendar.Mod(int(cal.Month.Zhi)+3, 12)),
	}.String()

	// 命宫／身宫：生月与生时地支皆按寅起序相加；宫干由年干推出。
	mingZhi, mingGan := mingGong(cal.Year.Gan, cal.Month.Zhi, cal.Hour.Zhi)
	shenZhi, shenGan := shenGong(cal.Year.Gan, cal.Month.Zhi, cal.Hour.Zhi)
	p.MingGong = calendar.GanZhi{Gan: mingGan, Zhi: mingZhi}.String()
	p.ShenGong = calendar.GanZhi{Gan: shenGan, Zhi: shenZhi}.String()

	p.ShenSha = analyzeShenSha(gz, dayGan)
	p.QiYun, p.DaYun = computeYun(birth, cal, dayGan, gender)

	p.School = map[string]string{
		"年界":   "立春换年",
		"月界":   "节换月（非中气）",
		"晚子时":  "23 点后日柱归次日（真太阳时后判定）",
		"十神藏干": "《渊海子平》通行表",
		"身强弱":  "得令+得地+得势三合粗算，属参考口径",
		"用神":   "默认扶抑派，调候仅给寒暖提示；从格候选只标注不裁决",
		"大运起法": "阳年男阴年女顺行数至下一节，阴年男阳年女逆行数至上一节；三日折一年",
	}

	chart := schema.Chart{
		Method:        schema.MethodBazi,
		Question:      in.Question,
		EngineVersion: Version,
		Payload:       p,
		Facts:         buildFacts(p, time.Now()),
		Warnings:      cal.Warnings,
	}
	if err := chart.Validate(); err != nil {
		return schema.Chart{}, err
	}
	return chart, nil
}

func orDefault(s, def string) string {
	if t := strings.TrimSpace(s); t != "" {
		return t
	}
	return def
}

// wuXingCount 统计四天干 + 四地支本气共八字的五行分布。
func wuXingCount(gz [4]calendar.GanZhi) map[string]int {
	count := map[string]int{"木": 0, "火": 0, "土": 0, "金": 0, "水": 0}
	for _, g := range gz {
		count[g.Gan.WuXing().String()]++
		count[g.Zhi.WuXing().String()]++
	}
	return count
}

// analyzeStrength 得令＋得地＋得势三合粗算，输出档位与依据。
func analyzeStrength(day calendar.Gan, gz [4]calendar.GanZhi) Strength {
	dw := day.WuXing()
	s := Strength{Basis: []string{}}
	score := 0

	// 得令：月支本气五行与日主的关系。
	monthPrimary := cangGanTable[gz[1].Zhi][0].gan
	mw := monthPrimary.WuXing()
	switch {
	case mw == dw:
		score += 3
		s.DeLing = true
		s.Basis = append(s.Basis, "月令本气与日主同五行，当令")
	case mw.Generates(dw):
		score += 2
		s.DeLing = true
		s.Basis = append(s.Basis, "月令本气生日主，得令")
	case dw.Generates(mw):
		score--
		s.Basis = append(s.Basis, "日主生日令，泄气")
	case dw.Overcomes(mw):
		score--
		s.Basis = append(s.Basis, "日主克月令，耗力")
	default:
		score -= 2
		s.Basis = append(s.Basis, "月令本气克日主，失令受制")
	}

	// 得地：四支通根（本气、中气中同我或生我者，每支最多 2）。
	deDi := 0
	for _, g := range gz {
		roots := 0
		for i, cg := range cangGanTable[g.Zhi] {
			if i > 1 {
				break // 余气力薄，不计根
			}
			cw := cg.gan.WuXing()
			if cw == dw || cw.Generates(dw) {
				roots++
			}
		}
		deDi += roots
	}
	score += deDi
	s.DeDi = deDi
	switch {
	case deDi >= 3:
		s.Basis = append(s.Basis, fmt.Sprintf("地支通根 %d 处，得地", deDi))
	case deDi == 0:
		s.Basis = append(s.Basis, "四支无根，身浮")
	}

	// 得势：年月时三干帮扶数。
	deShi := 0
	for i := 0; i < 4; i++ {
		if i == 2 {
			continue // 日干本身
		}
		gw := gz[i].Gan.WuXing()
		if gw == dw || gw.Generates(dw) {
			deShi++
		}
	}
	score += deShi
	s.DeShi = deShi
	if deShi >= 2 {
		s.Basis = append(s.Basis, fmt.Sprintf("天干帮扶 %d 处，得势", deShi))
	}

	// 八字以中和为贵，先扣日主自身一档再定档。
	score -= 2
	s.Score = score
	switch {
	case score >= 6:
		s.Tier = "身强"
	case score >= 3:
		s.Tier = "偏旺"
	case score >= 0:
		s.Tier = "中和"
	case score >= -4:
		s.Tier = "偏弱"
	default:
		s.Tier = "身弱"
	}

	// 从格候选：只标注，不裁决（从强从弱是格局层的重大学派分歧）。
	help := bool2int(s.DeLing)*3 + deDi + deShi
	if help >= 8 {
		s.Basis = append(s.Basis, "满盘比劫印绶，疑从强/专旺倾向，需按特殊格局复核")
	}
	if deDi == 0 && !s.DeLing && deShi == 0 {
		s.Basis = append(s.Basis, "干支无根无助，疑从弱/弃命倾向，需按特殊格局复核")
	}
	return s
}

func bool2int(b bool) int {
	if b {
		return 1
	}
	return 0
}

// analyzeGeJu 以月令定格：本气十神成格；比劫月令退取中气、余气；再不行看年干（外格）。
func analyzeGeJu(day calendar.Gan, gz [4]calendar.GanZhi, pillars [4]Pillar) GeJu {
	names := map[string]string{
		"正官": "正官格", "七杀": "七杀格", "正财": "正财格", "偏财": "偏财格",
		"正印": "正印格", "偏印": "偏印格", "食神": "食神格", "伤官": "伤官格",
	}
	for _, cg := range cangGanTable[gz[1].Zhi] {
		if name, ok := names[shiShen(day, cg.gan)]; ok {
			return GeJu{
				Name: name,
				Basis: fmt.Sprintf("月支%s藏%s（%s），%s对于日主成格",
					gz[1].Zhi, cg.gan, cg.tier, shiShen(day, cg.gan)),
			}
		}
	}
	if name, ok := names[pillars[0].GanShiShen]; ok {
		return GeJu{Name: name, Basis: "月令比劫，年干透出" + pillars[0].GanShen() + "，以年干取格"}
	}
	return GeJu{
		Name:  "建禄/月刃（特殊）",
		Basis: "月令与时干皆不见财官食印可取，属建禄、月刃一类，需按专旺外格细辨",
	}
}

// analyzeYongShen 扶抑法：强则克泄耗，弱则生扶；中和取偏弱一侧。调候只给季节寒暖提示。
func analyzeYongShen(day calendar.Gan, gz [4]calendar.GanZhi, s Strength) YongShen {
	dw := day.WuXing()
	ys := YongShen{Method: "扶抑法参考：旺则抑之（食伤/财/官杀），弱则扶之（印/比劫）；从格候选不在此裁决"}

	drain := []string{generatedOf(dw).String(), controlledOf(dw).String(), overcomesTo(dw).String()}
	support := []string{generatesTo(dw).String(), dw.String()}

	pick := func(cands []string) []string {
		best, bestN := cands[0], wuXingStrength(gz, cands[0])
		for _, c := range cands {
			if n := wuXingStrength(gz, c); n > bestN {
				best, bestN = c, n
			}
		}
		out := []string{best}
		for _, c := range cands {
			if c != best && wuXingStrength(gz, c) >= 1 {
				out = append(out, c)
			}
		}
		return out
	}

	switch s.Tier {
	case "身强", "偏旺":
		ys.Fuyi = pick(drain)
	case "偏弱", "身弱":
		ys.Fuyi = pick(support)
	default: // 中和：哪侧根浅补哪侧，两可时以生我者为先
		if wuXingStrength(gz, generatesTo(dw).String()) <= wuXingStrength(gz, controlledOf(dw).String()) {
			ys.Fuyi = pick(support)
		} else {
			ys.Fuyi = pick(drain)
		}
		ys.Method += "；日主中和，取用偏顺势，两可之间"
	}

	switch gz[1].Zhi {
	case calendar.ZhiHai, calendar.ZhiZi, calendar.ZhiChou:
		ys.Tiaohou = "冬生水寒，局中无火则调候宜暖（丙丁）"
	case calendar.ZhiSi, calendar.ZhiWu, calendar.ZhiWei:
		ys.Tiaohou = "夏火炎土燥，局中无水则调候宜润（壬癸）"
	}
	return ys
}

// 五行关系取值：dw 所生 / dw 所克 / 克 dw / 生 dw。
func generatedOf(dw calendar.WuXing) calendar.WuXing {
	for w := calendar.WuXing(calendar.WuXingMu); w < 5; w++ {
		if dw.Generates(w) {
			return w
		}
	}
	return dw
}

func controlledOf(dw calendar.WuXing) calendar.WuXing {
	for w := calendar.WuXing(calendar.WuXingMu); w < 5; w++ {
		if dw.Overcomes(w) {
			return w
		}
	}
	return dw
}

func overcomesTo(dw calendar.WuXing) calendar.WuXing {
	for w := calendar.WuXing(calendar.WuXingMu); w < 5; w++ {
		if w.Overcomes(dw) {
			return w
		}
	}
	return dw
}

func generatesTo(dw calendar.WuXing) calendar.WuXing {
	for w := calendar.WuXing(calendar.WuXingMu); w < 5; w++ {
		if w.Generates(dw) {
			return w
		}
	}
	return dw
}

func (p Pillar) GanShen() string { return p.GanShiShen }

// wuXingStrength 统计某五行在八字的显性数量（干 + 支本气）。
func wuXingStrength(gz [4]calendar.GanZhi, wx string) int {
	n := 0
	for _, g := range gz {
		if g.Gan.WuXing().String() == wx {
			n++
		}
		if g.Zhi.WuXing().String() == wx {
			n++
		}
	}
	return n
}

// ---- 命宫 / 身宫 ----
//
// 严格复刻《三命通会》起宫法（与 lunar-go EightChar 同公式，唯一区别是月支
// 用节气月而非农历月——八字必须用节气月，这是本项目对库的有意修正）：
//   命宫：以寅为1…丑为12 序，宫数 = 月序 + 时支序；≥14 用 26−和，否则 14−和。
//   身宫：宫数 = 月序 + 时支序；>12 则 −12。
//   宫干 =（年干序+1）×2 + 宫数，超 10 减 10。
// 详见 bazi_test.TestPalacesMatchLibraryGivenSameMonth：喂同一节气月支时与库逐字相同。

// monthZhiOrder 寅=1…卯=2…丑=12（lunar-go MONTH_ZHI 序）。
func monthZhiOrder(z calendar.Zhi) int { return calendar.Mod(int(z)-int(calendar.ZhiYin), 12) + 1 }

// zhiHourOrder 子=1…丑=2…亥=12（lunar-go ZHI 序，身宫用）。
func zhiHourOrder(z calendar.Zhi) int { return int(z) + 1 }

func mingGong(yearGan calendar.Gan, month, hour calendar.Zhi) (calendar.Zhi, calendar.Gan) {
	offset := monthZhiOrder(month) + monthZhiOrder(hour)
	if offset >= 14 {
		offset = 26 - offset
	} else {
		offset = 14 - offset
	}
	return palaceGZ(yearGan, offset)
}

func shenGong(yearGan calendar.Gan, month, hour calendar.Zhi) (calendar.Zhi, calendar.Gan) {
	offset := monthZhiOrder(month) + zhiHourOrder(hour)
	if offset > 12 {
		offset -= 12
	}
	return palaceGZ(yearGan, offset)
}

// palaceGZ offset 为 1…12 的寅序，返回该宫地支与宫干。
func palaceGZ(yearGan calendar.Gan, offset int) (calendar.Zhi, calendar.Gan) {
	offset = calendar.Mod(offset, 12)
	if offset == 0 {
		offset = 12
	}
	zhi := calendar.Zhi(calendar.Mod(int(calendar.ZhiYin)+offset-1, 12))
	ganIdx := (int(yearGan)+1)*2 + offset
	for ganIdx > 10 {
		ganIdx -= 10
	}
	return zhi, calendar.Gan(ganIdx - 1)
}

// ---- 神煞 ----

// analyzeShenSha 日支三合局查驿马/桃花/华盖（年支并参），日干查天乙/文昌/羊刃。
func analyzeShenSha(gz [4]calendar.GanZhi, day calendar.Gan) []ShenSha {
	var out []ShenSha
	add("驿马", "中性", sanHeTargets(maTable, gz), gz, &out)
	add("桃花", "中性", sanHeTargets(huaTable, gz), gz, &out)
	add("华盖", "中性", sanHeTargets(gaiTable, gz), gz, &out)
	add("天乙贵人", "吉", tianyi[day], gz, &out)
	add("文昌", "吉", wenchang[day], gz, &out)
	if day%2 == 0 { // 羊刃仅阳干
		add("羊刃", "凶", map[calendar.Zhi]bool{yangren[day]: true}, gz, &out)
	}
	return out
}

func add(name, kind string, targets map[calendar.Zhi]bool, gz [4]calendar.GanZhi, out *[]ShenSha) {
	if len(targets) == 0 {
		return
	}
	pilNames := [4]string{"年", "月", "日", "时"}
	for i, g := range gz {
		if targets[g.Zhi] {
			*out = append(*out, ShenSha{
				Name: name, Zhi: g.Zhi.String(), Pil: pilNames[i], Kind: kind,
			})
		}
	}
}

// sanHeTargets 以日支为主、年支为辅查三合局对应神煞支。
func sanHeTargets(table map[calendar.Zhi]calendar.Zhi, gz [4]calendar.GanZhi) map[calendar.Zhi]bool {
	set := map[calendar.Zhi]bool{}
	for _, z := range [2]calendar.Zhi{gz[2].Zhi, gz[0].Zhi} {
		if target, ok := table[z]; ok {
			set[target] = true
		}
	}
	return set
}

// 三合局长生位起马、沐浴位起桃花、墓库位起华盖。
var (
	maTable = map[calendar.Zhi]calendar.Zhi{
		calendar.ZhiShen: calendar.ZhiYin, calendar.ZhiZi: calendar.ZhiYin, calendar.ZhiChen: calendar.ZhiYin,
		calendar.ZhiYin: calendar.ZhiShen, calendar.ZhiWu: calendar.ZhiShen, calendar.ZhiXu: calendar.ZhiShen,
		calendar.ZhiSi: calendar.ZhiHai, calendar.ZhiYou: calendar.ZhiHai, calendar.ZhiChou: calendar.ZhiHai,
		calendar.ZhiHai: calendar.ZhiSi, calendar.ZhiMao: calendar.ZhiSi, calendar.ZhiWei: calendar.ZhiSi,
	}
	huaTable = map[calendar.Zhi]calendar.Zhi{
		calendar.ZhiShen: calendar.ZhiYou, calendar.ZhiZi: calendar.ZhiYou, calendar.ZhiChen: calendar.ZhiYou,
		calendar.ZhiYin: calendar.ZhiMao, calendar.ZhiWu: calendar.ZhiMao, calendar.ZhiXu: calendar.ZhiMao,
		calendar.ZhiSi: calendar.ZhiWu, calendar.ZhiYou: calendar.ZhiWu, calendar.ZhiChou: calendar.ZhiWu,
		calendar.ZhiHai: calendar.ZhiZi, calendar.ZhiMao: calendar.ZhiZi, calendar.ZhiWei: calendar.ZhiZi,
	}
	gaiTable = map[calendar.Zhi]calendar.Zhi{
		calendar.ZhiShen: calendar.ZhiChen, calendar.ZhiZi: calendar.ZhiChen, calendar.ZhiChen: calendar.ZhiChen,
		calendar.ZhiYin: calendar.ZhiXu, calendar.ZhiWu: calendar.ZhiXu, calendar.ZhiXu: calendar.ZhiXu,
		calendar.ZhiSi: calendar.ZhiChou, calendar.ZhiYou: calendar.ZhiChou, calendar.ZhiChou: calendar.ZhiChou,
		calendar.ZhiHai: calendar.ZhiWei, calendar.ZhiMao: calendar.ZhiWei, calendar.ZhiWei: calendar.ZhiWei,
	}
)

// tianyi 天乙贵人：甲戊庚牛羊，乙己鼠猴乡，丙丁猪鸡位，壬癸兔蛇藏，六辛逢马虎。
var tianyi = [10]map[calendar.Zhi]bool{
	{calendar.ZhiChou: true, calendar.ZhiWei: true}, // 甲
	{calendar.ZhiZi: true, calendar.ZhiShen: true},  // 乙
	{calendar.ZhiHai: true, calendar.ZhiYou: true},  // 丙
	{calendar.ZhiHai: true, calendar.ZhiYou: true},  // 丁
	{calendar.ZhiChou: true, calendar.ZhiWei: true}, // 戊
	{calendar.ZhiZi: true, calendar.ZhiShen: true},  // 己
	{calendar.ZhiChou: true, calendar.ZhiWei: true}, // 庚
	{calendar.ZhiWu: true, calendar.ZhiYin: true},   // 辛
	{calendar.ZhiMao: true, calendar.ZhiSi: true},   // 壬
	{calendar.ZhiMao: true, calendar.ZhiSi: true},   // 癸
}

// wenchang 文昌贵人：甲乙丙丁戊己庚辛壬癸 → 巳午申酉申酉亥子寅卯。
var wenchang = [10]map[calendar.Zhi]bool{
	{calendar.ZhiSi: true},   // 甲
	{calendar.ZhiWu: true},   // 乙
	{calendar.ZhiShen: true}, // 丙
	{calendar.ZhiYou: true},  // 丁
	{calendar.ZhiShen: true}, // 戊
	{calendar.ZhiYou: true},  // 己
	{calendar.ZhiHai: true},  // 庚
	{calendar.ZhiZi: true},   // 辛
	{calendar.ZhiYin: true},  // 壬
	{calendar.ZhiMao: true},  // 癸
}

// yangren 羊刃（仅阳干）：甲卯、丙午、戊午、庚酉、壬子。
var yangren = [10]calendar.Zhi{
	calendar.ZhiMao, 0, calendar.ZhiWu, 0, calendar.ZhiWu, 0, calendar.ZhiYou, 0, calendar.ZhiZi, 0,
}

// ---- 大运 ----

// computeYun 起运与十步大运。
//
// 起运折数采用通行的「三日折一年」分钟制口径：3 日 = 1 年、1 日 = 1 月（4 月？
// 不——1 日折 4 个月即 360 分）、1 刻余进时；起运公历年按 出生 + 年 + 月 + 日 + 时
// 的实际落点取，虚岁 = 起运年 - 出生年 + 1。与 lunar-go EightChar 的 sect=2
// 口径逐位对齐，交叉对拍见 bazi_test。
func computeYun(birth Birth, cal calendar.Context, day calendar.Gan, gender string) (QiYun, []DaYun) {
	yearYang := cal.Year.Gan%2 == 0
	man := gender == "male"
	forward := (yearYang && man) || (!yearYang && !man)

	q := QiYun{Forward: forward}
	var term calendar.Term
	var delta time.Duration
	var err error
	if forward {
		term, err = calendar.NextJie(birth.SolarTime)
		if err == nil {
			delta = term.At.Sub(birth.SolarTime)
		}
	} else {
		term, err = calendar.PrevJie(birth.SolarTime)
		if err == nil {
			delta = birth.SolarTime.Sub(term.At)
		}
	}
	if err != nil {
		// 交节数据不可用（极端年份）：起运按 1 岁占位，盘面其余部分仍完整。
		q.BaseTerm = "未定"
		q.StartAge, q.StartYear = 1, birth.SolarTime.Year()+1
	} else {
		minutes := int64(delta.Minutes())
		startYears := int(minutes / 4320)
		minutes -= int64(startYears) * 4320
		startMonths := int(minutes / 360)
		minutes -= int64(startMonths) * 360
		startDays := int(minutes / 12)
		minutes -= int64(startDays) * 12
		startHours := int(minutes) * 2

		q.BaseTerm = term.Name
		q.Days = fmt.Sprintf("折%d年%d个月%d日%d时", startYears, startMonths, startDays, startHours)

		startSolar := birth.SolarTime.AddDate(startYears, startMonths, startDays).Add(time.Duration(startHours) * time.Hour)
		q.StartYear = startSolar.Year()
		q.StartAge = q.StartYear - birth.SolarTime.Year() + 1 // 虚岁
	}

	step := 1
	if !forward {
		step = -1
	}
	monthIdx := cal.Month.Index()
	da := make([]DaYun, 0, 10)
	for i := 1; i <= 10; i++ {
		g := calendar.GanZhiFromIndex(monthIdx + step*i)
		primary := cangGanTable[g.Zhi][0].gan
		da = append(da, DaYun{
			Index:      i,
			GanZhi:     g.String(),
			Gan:        g.Gan.String(),
			Zhi:        g.Zhi.String(),
			GanShiShen: shiShen(day, g.Gan),
			ZhiShiShen: shiShen(day, primary),
			DiShi:      diShi(day, g.Zhi),
			StartAge:   q.StartAge + (i-1)*10,
			StartYear:  q.StartYear + (i-1)*10,
			EndYear:    q.StartYear + i*10 - 1,
		})
	}
	return q, da
}
