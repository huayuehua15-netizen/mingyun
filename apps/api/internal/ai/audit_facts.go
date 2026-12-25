package ai

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/huayuehua15-netizen/mingyun/paipan/liuyao"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

// 这一组校验专门盯“关系型事实”：不仅要求名词在 facts 里出现过，还要求
// 位置、归属、旺衰与盘面一致。只看名词是否出现是不够的——模型完全可以
// 把“景门”和“坎一宫”两个都写对，却把落宫安错。
//
// 所有检查都遵循同一条原则：facts 解析不出来就跳过，宁可不拦，也不误拦。
// 误拦会让用户拿不到解读；漏拦只是少挡一次编造。

const (
	ganChars = "甲乙丙丁戊己庚辛壬癸"
	zhiChars = "子丑寅卯辰巳午未申酉戌亥"
	yaoChars = "初二三四五上"
)

type issueCollector struct {
	seen map[string]bool
	out  []string
}

func newIssueCollector() *issueCollector {
	return &issueCollector{seen: make(map[string]bool)}
}

func (c *issueCollector) add(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if c.seen[msg] {
		return
	}
	c.seen[msg] = true
	c.out = append(c.out, msg)
}

func (c *issueCollector) issues() []string { return c.out }

// factByLabel 返回指定 label 的第一条事实值。
func factByLabel(facts []schema.Fact, label string) string {
	for _, f := range facts {
		if f.Label == label {
			return f.Value
		}
	}
	return ""
}

func factByKeyPrefix(facts []schema.Fact, prefix string) []schema.Fact {
	out := make([]schema.Fact, 0, len(facts))
	for _, f := range facts {
		if strings.HasPrefix(f.Key, prefix) {
			out = append(out, f)
		}
	}
	return out
}

// extractZhi 按出现顺序取出一段文本里的地支。
func extractZhi(s string) []string {
	out := make([]string, 0, 4)
	for _, r := range s {
		if strings.ContainsRune(zhiChars, r) {
			out = append(out, string(r))
		}
	}
	return out
}

func lastRune(s string) string {
	runes := []rune(strings.TrimSpace(s))
	if len(runes) == 0 {
		return ""
	}
	return string(runes[len(runes)-1])
}

func zhiIndex(z string) int {
	for i, r := range []rune(zhiChars) {
		if string(r) == z {
			return i
		}
	}
	return -1
}

func branchChong(a, b string) bool {
	ai, bi := zhiIndex(a), zhiIndex(b)
	if ai < 0 || bi < 0 {
		return false
	}
	return (ai-bi+12)%12 == 6
}

func branchLiuHe(a, b string) bool {
	ai, bi := zhiIndex(a), zhiIndex(b)
	if ai < 0 || bi < 0 {
		return false
	}
	return (ai+bi)%12 == 1
}

func sameStringSet(a, b []string) bool {
	sa := make(map[string]bool, len(a))
	for _, v := range a {
		sa[v] = true
	}
	sb := make(map[string]bool, len(b))
	for _, v := range b {
		sb[v] = true
	}
	if len(sa) != len(sb) {
		return false
	}
	for v := range sa {
		if !sb[v] {
			return false
		}
	}
	return true
}

func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// matchGanZhiClaim 比较盘面干支与文本里的写法。文本可能只写地支（亥月），
// 也可能写完整干支（己亥月）；两种都接受，写错就拦。
func matchGanZhiClaim(claim, truth string) bool {
	claim = strings.TrimSpace(claim)
	if claim == "" || truth == "" {
		return true
	}
	if len([]rune(claim)) == 1 {
		return strings.HasSuffix(truth, claim)
	}
	return claim == truth
}

func runeLen(s string) int { return len([]rune(s)) }

// ---------------------------------------------------------------------------
// 六爻
// ---------------------------------------------------------------------------

type yaoTruth struct {
	pos     int
	ganZhi  string
	zhi     string
	wuXing  string
	liuQin  string
	liuShen string
	moving  bool
	marks   map[string]bool
}

type liuYaoTruth struct {
	month      string
	day        string
	kong       []string
	lines      map[int]*yaoTruth
	useShenPos map[string][]int
	useShenFu  map[string][]int
	useShenOut map[string]bool
	benPalace  string
	benName    string
	bianPalace string
	bianName   string
	hasBian    bool
	anyMoving  bool
	allMoving  bool
}

var liuYaoMarkSet = map[string]bool{
	"旺": true, "相": true, "休": true, "囚": true, "死": true,
	"日生": true, "日扶": true, "日克": true, "日冲": true, "日合": true,
	"月破": true, "旬空": true, "入墓": true, "暗动": true,
}

func parseLiuYaoTruth(facts []schema.Fact) *liuYaoTruth {
	t := &liuYaoTruth{
		lines:      make(map[int]*yaoTruth, 6),
		useShenPos: make(map[string][]int),
		useShenFu:  make(map[string][]int),
		useShenOut: make(map[string]bool),
	}

	if v := factByLabel(facts, "月建日辰"); v != "" {
		for _, part := range strings.Split(v, "，") {
			part = strings.TrimSpace(part)
			switch {
			case strings.HasPrefix(part, "月建"):
				t.month = strings.TrimPrefix(part, "月建")
			case strings.HasPrefix(part, "日辰"):
				t.day = strings.TrimPrefix(part, "日辰")
			}
		}
	}
	if v := factByLabel(facts, "旬空"); v != "" {
		t.kong = extractZhi(v)
	}
	if v := factByLabel(facts, "本卦"); v != "" {
		t.benPalace = palaceOfGuaFact(v)
		t.benName = matchHexagramPrefix(v)
	}
	if v := factByLabel(facts, "变卦"); v != "" {
		t.bianPalace = palaceOfGuaFact(v)
		t.bianName = matchHexagramPrefix(v)
		t.hasBian = true
	}

	movingCount := 0
	for _, f := range facts {
		pos, ok := yaoPositions[f.Label]
		if !ok || strings.Contains(f.Label, "变") {
			continue
		}
		line := &yaoTruth{pos: pos, marks: make(map[string]bool)}
		tokens := strings.Split(f.Value, "｜")
		for i, raw := range tokens {
			raw = strings.TrimSpace(raw)
			// 末段旺衰/状态标记用顿号连写，如“旺、日冲、暗动”；
			// 必须先拆开，否则整串匹配不上，会把真实存在的暗动等标记漏掉。
			parts := []string{raw}
			if i >= 2 {
				parts = strings.Split(raw, "、")
			}
			for _, token := range parts {
				token = strings.TrimSpace(token)
				switch {
				case i == 1:
					runes := []rune(token)
					if len(runes) >= 2 {
						line.ganZhi = string(runes[:2])
						line.zhi = string(runes[1])
					}
					if len(runes) >= 3 {
						line.wuXing = string(runes[2])
					}
				case liuQinSet[token]:
					line.liuQin = token
				case liuShenSet[token]:
					line.liuShen = token
				case token == "动":
					line.moving = true
				case liuYaoMarkSet[token]:
					line.marks[token] = true
				}
			}
		}
		if line.moving {
			movingCount++
		}
		// 老盘或测试夹具可能没把全局状态写进单爻，这里按日月建补一次，
		// 避免把“旬空/月破/日冲/日合”误判成编造。
		if line.zhi != "" {
			monthZhi := lastRune(t.month)
			dayZhi := lastRune(t.day)
			if containsString(t.kong, line.zhi) {
				line.marks["旬空"] = true
			}
			if monthZhi != "" && branchChong(monthZhi, line.zhi) {
				line.marks["月破"] = true
			}
			if dayZhi != "" {
				if branchChong(dayZhi, line.zhi) {
					line.marks["日冲"] = true
				}
				if branchLiuHe(dayZhi, line.zhi) {
					line.marks["日合"] = true
				}
			}
		}
		t.lines[pos] = line
	}
	t.anyMoving = movingCount > 0
	t.allMoving = movingCount == 6

	if v := factByLabel(facts, "用神"); v != "" {
		for _, segment := range strings.Split(v, "；") {
			segment = strings.TrimSpace(segment)
			if rest, ok := strings.CutPrefix(segment, "用神爻位："); ok {
				for _, item := range strings.Split(rest, "；") {
					item = strings.TrimSpace(item)
					idx := strings.Index(item, "在")
					if idx <= 0 {
						continue
					}
					name := item[:idx]
					t.useShenPos[name] = append(t.useShenPos[name], extractYaoPositions(item)...)
				}
			}
			if rest, ok := strings.CutPrefix(segment, "用神伏藏："); ok {
				for _, item := range strings.Split(rest, "；") {
					item = strings.TrimSpace(item)
					idx := strings.Index(item, "伏于")
					if idx <= 0 {
						continue
					}
					name := item[:idx]
					t.useShenFu[name] = append(t.useShenFu[name], extractYaoPositions(item)...)
				}
			}
			if rest, ok := strings.CutPrefix(segment, "用神不现："); ok {
				for _, name := range strings.Split(rest, "、") {
					if name = strings.TrimSpace(name); name != "" {
						t.useShenOut[name] = true
					}
				}
			}
		}
	}
	return t
}

// palaceOfGuaFact 从“泽火革（坎宫·六世，宫五行水）”里取宫名。
func palaceOfGuaFact(v string) string {
	start := strings.Index(v, "（")
	if start < 0 {
		return ""
	}
	rest := v[start:]
	end := strings.Index(rest, "宫")
	if end < 0 {
		return ""
	}
	runes := []rune(rest)
	// “（坎宫”：宫字前一字即宫卦名。
	if len(runes) < 2 {
		return ""
	}
	for i := 1; i < len(runes); i++ {
		if runes[i] == '宫' {
			return string(runes[i-1])
		}
	}
	return ""
}

// extractYaoPositions 从“父母在二爻、上爻”里抽出 2、6。
func extractYaoPositions(s string) []int {
	var out []int
	runes := []rune(s)
	for i := 0; i+1 < len(runes); i++ {
		if runes[i+1] != '爻' {
			continue
		}
		switch runes[i] {
		case '初':
			out = append(out, 1)
		case '二':
			out = append(out, 2)
		case '三':
			out = append(out, 3)
		case '四':
			out = append(out, 4)
		case '五':
			out = append(out, 5)
		case '上':
			out = append(out, 6)
		}
	}
	return out
}

var (
	reMonthJian    = regexp.MustCompile(`月建\s*(?:为|是|在|：|:)?\s*([` + ganChars + `]?[` + zhiChars + `])`)
	reDayGanZhi    = regexp.MustCompile(`(?:日辰|日建|日干支)\s*(?:为|是|在|：|:)?\s*([` + ganChars + `]?[` + zhiChars + `])`)
	reXunKong      = regexp.MustCompile(`(?:旬空|空亡)\s*(?:为|是|在|：|:)?\s*([` + zhiChars + `、，,和与\s]{1,16})`)
	reBenPalace    = regexp.MustCompile(`本卦\s*(?:属|为|在|归|：|:)?\s*([乾兑离震巽坎艮坤])宫`)
	reBianPalace   = regexp.MustCompile(`变卦\s*(?:属|为|在|归|：|:)?\s*([乾兑离震巽坎艮坤])宫`)
	reNoMoving     = regexp.MustCompile(`(?:六爻皆静|六爻安静|六爻不动|无动爻|没有动爻|卦中无动)`)
	reAllMoving    = regexp.MustCompile(`六爻皆动|六爻全动|六爻俱动`)
	reMovingAt     = regexp.MustCompile(`动爻\s*(?:为|是|在|：|:)?\s*([` + yaoChars + `])爻`)
	reGuaRole      = regexp.MustCompile(`(本卦|变卦|之卦)\s*(?:为|是|即|：|:)?\s*(` + strings.Join(allHexagramNames(), "|") + `)`)
	reYaoState     = regexp.MustCompile(`([` + yaoChars + `])爻[^。；，、\n]{0,10}?(?:为|属|临|逢|遇|得|被|落|处|见)(旺相|休囚|旺|相|休|囚|死)(?:相|地|气)?`)
	reYaoFlag      = regexp.MustCompile(`([` + yaoChars + `])爻[^。；，、\n]{0,12}?(月破|日破|日冲|日合|旬空|空亡|入墓|暗动)`)
	reUseShenAt    = regexp.MustCompile(`(?:主)?用神[^。；，、\n]{0,8}?(?:落|在|居|临|坐|伏)\s*([` + yaoChars + `])爻`)
	reUseShenFlag  = regexp.MustCompile(`用神[^。；，、\n]{0,10}?(月破|日破|日冲|日合|旬空|空亡|入墓|暗动)`)
	reUseShenState = regexp.MustCompile(`用神[^。；，、\n]{0,10}?(?:为|属|临|逢|遇|得|被|落|处|见)(旺相|休囚|旺|相|休|囚|死)`)
)

func auditLiuYaoFactRoles(text string, facts []schema.Fact) []string {
	t := parseLiuYaoTruth(facts)
	if len(t.lines) == 0 {
		return nil
	}
	c := newIssueCollector()

	// 月建、日辰：写成别的干支会直接影响旺衰判断，必须拦。
	for _, loc := range reMonthJian.FindAllStringSubmatchIndex(text, -1) {
		claim := text[loc[2]:loc[3]]
		if negatedBefore(text, loc[0]) {
			continue
		}
		if t.month != "" && !matchGanZhiClaim(claim, t.month) {
			c.add("月建应为%s，输出却写成%s", t.month, claim)
		}
	}
	for _, loc := range reDayGanZhi.FindAllStringSubmatchIndex(text, -1) {
		claim := text[loc[2]:loc[3]]
		if negatedBefore(text, loc[0]) {
			continue
		}
		if t.day != "" && !matchGanZhiClaim(claim, t.day) {
			c.add("日辰应为%s，输出却写成%s", t.day, claim)
		}
	}

	// 旬空：只允许盘面给出的两支。
	if len(t.kong) > 0 {
		for _, loc := range reXunKong.FindAllStringSubmatchIndex(text, -1) {
			if negatedBefore(text, loc[0]) {
				continue
			}
			claim := extractZhi(text[loc[2]:loc[3]])
			if len(claim) == 0 {
				continue
			}
			if !sameStringSet(claim, t.kong) {
				c.add("旬空为%s，输出却写成%s", strings.Join(t.kong, "、"), strings.Join(claim, "、"))
			}
		}
	}

	// 本卦、变卦的宫位。
	if t.benPalace != "" {
		for _, m := range reBenPalace.FindAllStringSubmatch(text, -1) {
			if m[1] != t.benPalace {
				c.add("本卦属%s宫，输出却写成%s宫", t.benPalace, m[1])
			}
		}
	}
	for _, m := range reBianPalace.FindAllStringSubmatch(text, -1) {
		if !t.hasBian {
			c.add("盘面无变卦，输出却写成变卦%s宫", m[1])
			continue
		}
		if t.bianPalace != "" && m[1] != t.bianPalace {
			c.add("变卦属%s宫，输出却写成%s宫", t.bianPalace, m[1])
		}
	}

	// 本卦、变卦的角色句：防止把两个卦名互换或给静卦补出一个变卦。
	if t.benName != "" {
		for _, m := range reGuaRole.FindAllStringSubmatch(text, -1) {
			role := m[1]
			got := m[2]
			switch role {
			case "本卦":
				if got != t.benName {
					c.add("本卦应为%s，输出却写成%s", t.benName, got)
				}
			case "变卦", "之卦":
				if !t.hasBian {
					c.add("盘面无变卦，输出却写成变卦%s", got)
					continue
				}
				if t.bianName != "" && got != t.bianName {
					c.add("变卦应为%s，输出却写成%s", t.bianName, got)
				}
			}
		}
	}

	// 动静总述。
	if !t.anyMoving {
		if reAllMoving.MatchString(text) {
			c.add("盘面六爻皆静，输出却说六爻皆动")
		}
	}
	if t.anyMoving && !t.allMoving {
		for _, loc := range reNoMoving.FindAllStringIndex(text, -1) {
			if !negatedBefore(text, loc[0]) {
				c.add("盘面有动爻，输出却说无动爻")
				break
			}
		}
		if reAllMoving.MatchString(text) {
			c.add("盘面并非六爻皆动，输出却说六爻皆动")
		}
	}
	for _, m := range reMovingAt.FindAllStringSubmatch(text, -1) {
		pos := yaoPositions[m[1]+"爻"]
		if line, ok := t.lines[pos]; ok && !line.moving {
			c.add("动爻写明在%s，盘面此爻为静", m[1]+"爻")
		}
	}

	// 单爻旺衰与状态。
	for _, loc := range reYaoState.FindAllStringSubmatchIndex(text, -1) {
		pos := yaoPositions[text[loc[2]:loc[3]]+"爻"]
		line := t.lines[pos]
		if line == nil || negatedBefore(text, loc[4]) {
			continue
		}
		state := text[loc[4]:loc[5]]
		if !yaoStateMatches(state, line.marks) {
			c.add("%s月建状态与盘面不符：输出写%s，盘面为%s", text[loc[2]:loc[3]]+"爻", state, marksText(line.marks))
		}
	}
	for _, loc := range reYaoFlag.FindAllStringSubmatchIndex(text, -1) {
		pos := yaoPositions[text[loc[2]:loc[3]]+"爻"]
		line := t.lines[pos]
		if line == nil || negatedBefore(text, loc[4]) {
			continue
		}
		flag := text[loc[4]:loc[5]]
		// 土行墓库流派不一，盘面未标；土爻说入墓不算编造盘面。
		if flag == "入墓" && line.wuXing == "土" {
			continue
		}
		if !yaoFlagMatches(flag, line.marks) {
			c.add("%s写%s，盘面标记为%s", text[loc[2]:loc[3]]+"爻", flag, marksText(line.marks))
		}
	}

	// 用神爻位与用神状态。
	if len(t.useShenPos) > 0 || len(t.useShenFu) > 0 {
		allowed := make(map[int]bool)
		for _, positions := range t.useShenPos {
			for _, pos := range positions {
				allowed[pos] = true
			}
		}
		for _, positions := range t.useShenFu {
			for _, pos := range positions {
				allowed[pos] = true
			}
		}
		if len(allowed) > 0 {
			for _, loc := range reUseShenAt.FindAllStringSubmatchIndex(text, -1) {
				if negatedBefore(text, loc[2]) {
					continue
				}
				pos := yaoPositions[text[loc[2]:loc[3]]+"爻"]
				if !allowed[pos] {
					c.add("用神不在%s，盘面用神落在%s", text[loc[2]:loc[3]]+"爻", positionsText(allowed))
				}
			}
		}
	}

	if !hasAnyMissing(t.useShenOut) {
		for _, loc := range reUseShenFlag.FindAllStringSubmatchIndex(text, -1) {
			if negatedBefore(text, loc[2]) {
				continue
			}
			flag := text[loc[2]:loc[3]]
			if !anyUseShenLineMatches(t, flag, false) {
				c.add("用神写%s，但用神所在爻没有这个标记", flag)
			}
		}
		for _, loc := range reUseShenState.FindAllStringSubmatchIndex(text, -1) {
			if negatedBefore(text, loc[2]) {
				continue
			}
			state := text[loc[2]:loc[3]]
			if !anyUseShenLineMatches(t, state, true) {
				c.add("用神月建状态写%s，但用神所在爻不是这个状态", state)
			}
		}
	}

	return c.issues()
}

func hasAnyMissing(m map[string]bool) bool { return len(m) > 0 }

func yaoStateMatches(state string, marks map[string]bool) bool {
	switch state {
	case "旺相":
		return marks["旺"] || marks["相"]
	case "休囚":
		return marks["休"] || marks["囚"]
	default:
		return marks[state]
	}
}

func yaoFlagMatches(flag string, marks map[string]bool) bool {
	switch flag {
	case "日破":
		return marks["日冲"]
	case "空亡":
		return marks["旬空"]
	default:
		return marks[flag]
	}
}

func marksText(marks map[string]bool) string {
	if len(marks) == 0 {
		return "无特别标记"
	}
	order := []string{"旺", "相", "休", "囚", "死", "日生", "日扶", "日克", "日冲", "日合", "月破", "旬空", "入墓", "暗动"}
	var out []string
	for _, m := range order {
		if marks[m] {
			out = append(out, m)
		}
	}
	return strings.Join(out, "、")
}

func positionsText(positions map[int]bool) string {
	names := []string{"初爻", "二爻", "三爻", "四爻", "五爻", "上爻"}
	var out []string
	for i := 1; i <= 6; i++ {
		if positions[i] {
			out = append(out, names[i-1])
		}
	}
	return strings.Join(out, "、")
}

// anyUseShenLineMatches 检查用神所在爻里是否至少有一爻带指定状态。
// stateWord 为 true 时按月建旺衰比较，否则按单爻标记比较。
func anyUseShenLineMatches(t *liuYaoTruth, claim string, stateWord bool) bool {
	positions := make([]int, 0, 4)
	for _, ps := range t.useShenPos {
		positions = append(positions, ps...)
	}
	if len(positions) == 0 {
		for _, ps := range t.useShenFu {
			positions = append(positions, ps...)
		}
	}
	if len(positions) == 0 {
		return true
	}
	for _, pos := range positions {
		line := t.lines[pos]
		if line == nil {
			continue
		}
		// 土行墓库未定，用神是土爻时说入墓不按编造处理。
		if !stateWord && claim == "入墓" && line.wuXing == "土" {
			return true
		}
		if stateWord {
			if yaoStateMatches(claim, line.marks) {
				return true
			}
			continue
		}
		if yaoFlagMatches(claim, line.marks) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// 大六壬
// ---------------------------------------------------------------------------

type daLiuRenTruth struct {
	chuan       map[string]string   // 初传/中传/末传 → 支
	keRelation  map[int]string      // 第 N 课 → 下贼上/上克下/下生上/上生下
	ketiTokens  map[string]bool     // 课体事实里出现的词
	jiangEarth  map[string][]string // 天将 → 所临地盘支
	jiangHeaven map[string][]string // 天将 → 所乘天盘支
}

var daLiuRenJiangNames = []string{
	"贵人", "螣蛇", "朱雀", "六合", "勾陈", "青龙",
	"天空", "白虎", "太常", "玄武", "太阴", "天后",
}

func parseDaLiuRenTruth(facts []schema.Fact) *daLiuRenTruth {
	t := &daLiuRenTruth{
		chuan:       make(map[string]string, 3),
		keRelation:  make(map[int]string, 4),
		ketiTokens:  make(map[string]bool),
		jiangEarth:  make(map[string][]string),
		jiangHeaven: make(map[string][]string),
	}
	for _, f := range facts {
		if !strings.HasPrefix(f.Label, "第") || !strings.HasSuffix(f.Label, "课") {
			continue
		}
		raw := strings.TrimSuffix(strings.TrimPrefix(f.Label, "第"), "课")
		idx, err := strconv.Atoi(raw)
		if err != nil || idx < 1 || idx > 4 {
			continue
		}
		for _, rel := range []string{"下贼上", "上克下", "下生上", "上生下"} {
			if strings.Contains(f.Value, rel) {
				t.keRelation[idx] = rel
				break
			}
		}
	}
	for _, name := range []string{"初传", "中传", "末传"} {
		if v := factByLabel(facts, name); v != "" {
			zs := extractZhi(v)
			if len(zs) > 0 {
				t.chuan[name] = zs[0]
			}
		}
	}
	if v := factByLabel(facts, "课体"); v != "" {
		for _, token := range strings.Split(v, "·") {
			if token = strings.TrimSpace(token); token != "" {
				t.ketiTokens[token] = true
			}
		}
	}
	for _, f := range facts {
		if !strings.HasPrefix(f.Label, "地盘") {
			continue
		}
		earth := strings.TrimPrefix(f.Label, "地盘")
		if runeLen(earth) != 1 {
			continue
		}
		tokens := strings.Split(f.Value, "·")
		var heaven, jiang string
		for _, token := range tokens {
			token = strings.TrimSpace(token)
			if strings.HasPrefix(token, "天盘") {
				heaven = strings.TrimPrefix(token, "天盘")
			}
			if containsString(daLiuRenJiangNames, token) {
				jiang = token
			}
		}
		if jiang == "" {
			continue
		}
		t.jiangEarth[jiang] = append(t.jiangEarth[jiang], earth)
		if heaven != "" {
			t.jiangHeaven[jiang] = append(t.jiangHeaven[jiang], heaven)
		}
	}
	return t
}

var (
	reChuanAt    = regexp.MustCompile(`(初传|中传|末传)\s*(?:为|是|取|落|在|：|:)?\s*([` + zhiChars + `])`)
	reKeRelation = regexp.MustCompile(`第\s*([一二三四1-4])\s*课[^。；，、\n]{0,10}?(下贼上|上克下|下生上|上生下)`)
	reSanChuan   = regexp.MustCompile(`三传\s*(?:为|是|作|：|:)?\s*([` + zhiChars + `])[、，,→\-—>＞\s]*([` + zhiChars + `])[、，,→\-—>＞\s]*([` + zhiChars + `])`)
	reJiangLin   = regexp.MustCompile(`(贵人|螣蛇|腾蛇|朱雀|六合|勾陈|青龙|天空|白虎|太常|玄武|太阴|天后)\s*(?:临|加)\s*([` + zhiChars + `])`)
	reJiangCheng = regexp.MustCompile(`(贵人|螣蛇|腾蛇|朱雀|六合|勾陈|青龙|天空|白虎|太常|玄武|太阴|天后)\s*乘\s*([` + zhiChars + `])`)
	reKeTi       = regexp.MustCompile(`(?:课体|此课|本课|这一课)\s*(?:为|是|属|成|：|:)?\s*(贼克|比用|涉害|遥克|昴星|别责|八专|伏吟|返吟|重审|元首|知一|蒿矢|弹射|虎视|冬蛇掩目|自任|自信|无依)`)
)

func auditDaLiuRenFactRoles(text string, facts []schema.Fact) []string {
	t := parseDaLiuRenTruth(facts)
	if len(t.chuan) == 0 && len(t.jiangEarth) == 0 {
		return nil
	}
	c := newIssueCollector()

	for _, m := range reChuanAt.FindAllStringSubmatch(text, -1) {
		want, ok := t.chuan[m[1]]
		if !ok {
			continue
		}
		if m[2] != want {
			c.add("%s应为%s，输出却写成%s", m[1], want, m[2])
		}
	}
	for _, m := range reSanChuan.FindAllStringSubmatch(text, -1) {
		got := []string{m[1], m[2], m[3]}
		want := []string{t.chuan["初传"], t.chuan["中传"], t.chuan["末传"]}
		if want[0] == "" || want[1] == "" || want[2] == "" {
			continue
		}
		for i := range got {
			if got[i] != want[i] {
				c.add("三传顺序应为%s→%s→%s，输出却写成%s→%s→%s",
					want[0], want[1], want[2], got[0], got[1], got[2])
				break
			}
		}
	}

	for _, m := range reJiangLin.FindAllStringSubmatch(text, -1) {
		jiang := normalizeTengShe(m[1])
		if len(t.jiangEarth[jiang]) == 0 {
			continue
		}
		if !containsString(t.jiangEarth[jiang], m[2]) {
			c.add("%s临%s，盘面%s临%s", jiang, m[2], jiang, strings.Join(t.jiangEarth[jiang], "、"))
		}
	}
	for _, m := range reJiangCheng.FindAllStringSubmatch(text, -1) {
		jiang := normalizeTengShe(m[1])
		if len(t.jiangHeaven[jiang]) == 0 {
			continue
		}
		if !containsString(t.jiangHeaven[jiang], m[2]) {
			c.add("%s乘%s，盘面%s乘%s", jiang, m[2], jiang, strings.Join(t.jiangHeaven[jiang], "、"))
		}
	}

	for _, m := range reKeTi.FindAllStringSubmatch(text, -1) {
		if !t.ketiTokens[m[1]] {
			c.add("课体应为%s，输出却写成%s", ketiText(t.ketiTokens), m[1])
		}
	}
	for _, loc := range reKeRelation.FindAllStringSubmatchIndex(text, -1) {
		idx := normalizeKeIndex(text[loc[2]:loc[3]])
		want, ok := t.keRelation[idx]
		if !ok {
			continue
		}
		if got := text[loc[4]:loc[5]]; got != want {
			c.add("第%d课应为%s，输出却写成%s", idx, want, got)
		}
	}
	return c.issues()
}

func normalizeKeIndex(s string) int {
	switch s {
	case "一", "1":
		return 1
	case "二", "2":
		return 2
	case "三", "3":
		return 3
	case "四", "4":
		return 4
	}
	return 0
}

func normalizeTengShe(s string) string {
	if s == "腾蛇" {
		return "螣蛇"
	}
	return s
}

func ketiText(tokens map[string]bool) string {
	var out []string
	for token := range tokens {
		out = append(out, token)
	}
	return strings.Join(out, "·")
}

// ---------------------------------------------------------------------------
// 紫微斗数
// ---------------------------------------------------------------------------

var ziWeiStarNames = []string{
	"紫微", "天机", "太阳", "武曲", "天同", "廉贞",
	"天府", "太阴", "贪狼", "巨门", "天相", "天梁", "七杀", "破军",
	"左辅", "右弼", "文昌", "文曲", "天魁", "天钺", "禄存", "擎羊", "陀罗",
	"火星", "铃星", "地空", "地劫", "天马",
}

var ziWeiPalaceNames = []string{"命宫", "兄弟宫", "夫妻宫", "子女宫", "财帛宫", "疾厄宫", "迁移宫", "交友宫", "官禄宫", "田宅宫", "福德宫", "父母宫"}

type ziWeiTruth struct {
	starBranch          map[string]string
	palaceBranch        map[string]string
	liunianPalaceBranch map[string]string
	ming                string
	shen                string
	ju                  string
	daxianRanges        map[string]bool
}

func parseZiWeiTruth(facts []schema.Fact) *ziWeiTruth {
	t := &ziWeiTruth{
		starBranch:          make(map[string]string),
		palaceBranch:        make(map[string]string),
		liunianPalaceBranch: make(map[string]string),
		ming:                "",
		shen:                "",
		ju:                  factByLabel(facts, "五行局"),
		daxianRanges:        make(map[string]bool),
	}
	for _, f := range factByKeyPrefix(facts, "ziwei.palace.") {
		branch := ""
		if zs := extractZhi(f.Label); len(zs) > 0 {
			branch = zs[0]
		}
		if branch == "" {
			if zs := extractZhi(f.Value); len(zs) > 0 {
				branch = zs[0]
			}
		}
		if branch != "" {
			t.palaceBranch[f.Label] = branch
		}
		for _, token := range strings.Split(f.Value, "·") {
			token = strings.TrimSpace(token)
			for _, prefix := range []string{"主星 ", "辅星 "} {
				rest, ok := strings.CutPrefix(token, prefix)
				if !ok {
					continue
				}
				for _, starToken := range strings.Split(rest, "、") {
					star := starNameOnly(starToken)
					if star != "" && branch != "" {
						t.starBranch[star] = branch
					}
				}
			}
		}
	}
	if v := factByLabel(facts, "命宫"); v != "" {
		if zs := extractZhi(v); len(zs) > 0 {
			t.ming = zs[0]
		}
	}
	if v := factByLabel(facts, "身宫"); v != "" {
		if zs := extractZhi(v); len(zs) > 0 {
			t.shen = zs[0]
		}
	}
	if v := factByLabel(facts, "流年十二宫"); v != "" {
		for _, m := range reLiuNianPalaceAtBranch.FindAllStringSubmatch(v, -1) {
			t.liunianPalaceBranch[m[1]] = m[2]
		}
	}
	for _, f := range facts {
		if strings.Contains(f.Value, "大限") {
			for _, m := range regexp.MustCompile(`(\d{1,3})\s*[—\-]\s*(\d{1,3})`).FindAllStringSubmatch(f.Value, -1) {
				t.daxianRanges[m[1]+"—"+m[2]] = true
			}
		}
	}
	return t
}

func starNameOnly(token string) string {
	token = strings.TrimSpace(token)
	if idx := strings.Index(token, "化"); idx > 0 {
		token = token[:idx]
	}
	return strings.TrimSpace(token)
}

var (
	reStarAtBranch          = regexp.MustCompile(`(` + strings.Join(ziWeiStarNames, "|") + `)\s*(?:星)?\s*(?:在|落|坐|守|临|居|入)\s*([` + zhiChars + `])宫`)
	reStarAtPalace          = regexp.MustCompile(`(` + strings.Join(ziWeiStarNames, "|") + `)\s*(?:星)?\s*(?:在|落|坐|守|临|居|入)\s*(命|兄弟|夫妻|子女|财帛|疾厄|迁移|交友|官禄|田宅|福德|父母)宫`)
	rePalaceHasStar         = regexp.MustCompile(`(命|兄弟|夫妻|子女|财帛|疾厄|迁移|交友|官禄|田宅|福德|父母)宫\s*(?:坐|守|有|见|是|临)\s*(` + strings.Join(ziWeiStarNames, "|") + `)`)
	reBranchHasStar         = regexp.MustCompile(`([` + zhiChars + `])宫\s*(?:坐|守|有|见|是|临)\s*(` + strings.Join(ziWeiStarNames, "|") + `)`)
	reMingShenAt            = regexp.MustCompile(`(命宫|身宫)\s*(?:在|落|坐|居|临)\s*([` + zhiChars + `])宫?`)
	reJuNumber              = regexp.MustCompile(`([水木金土火])([二三四五六])局`)
	reDaxianRange           = regexp.MustCompile(`大限[^。；，\n]{0,10}?(\d{1,3})\s*[—\-~至到]\s*(\d{1,3})\s*岁`)
	reTwoStarsSamePalace    = regexp.MustCompile(`(` + strings.Join(ziWeiStarNames, "|") + `)\s*[、和与]?\s*(?:星)?\s*(` + strings.Join(ziWeiStarNames, "|") + `)\s*(?:同宫|同度|同守)`)
	reStarHuaAtBranch       = regexp.MustCompile(`(` + strings.Join(ziWeiStarNames, "|") + `)化(禄|权|科|忌)\s*(?:在|落|坐|守|居)\s*([` + zhiChars + `])宫`)
	reLiuNianPalaceAtBranch = regexp.MustCompile(`流年(命|兄弟|夫妻|子女|财帛|疾厄|迁移|交友|官禄|田宅|福德|父母)宫?\s*在\s*([` + zhiChars + `])`)
	reLiuNianPalaceStar     = regexp.MustCompile(`流年(命|兄弟|夫妻|子女|财帛|疾厄|迁移|交友|官禄|田宅|福德|父母)宫?(?:落|在|为|见|坐|守|临|有)?\s*(` + strings.Join(ziWeiStarNames, "|") + `)`)
)

func auditZiWeiFactRoles(text string, facts []schema.Fact) []string {
	t := parseZiWeiTruth(facts)
	if len(t.starBranch) == 0 && t.ming == "" {
		return nil
	}
	c := newIssueCollector()

	for _, m := range reStarAtBranch.FindAllStringSubmatch(text, -1) {
		want, ok := t.starBranch[m[1]]
		if !ok {
			continue
		}
		if m[2] != want {
			c.add("%s在%s宫，盘面%s在%s宫", m[1], m[2], m[1], want)
		}
	}
	for _, m := range reStarAtPalace.FindAllStringSubmatch(text, -1) {
		want, ok := t.starBranch[m[1]]
		if !ok {
			continue
		}
		palaceBranch, ok := t.palaceBranch[m[2]+"宫"]
		if !ok {
			continue
		}
		if want != palaceBranch {
			c.add("%s在%s，盘面%s在%s宫", m[1], m[2]+"宫", m[1], want)
		}
	}
	for _, m := range rePalaceHasStar.FindAllStringSubmatch(text, -1) {
		want, ok := t.starBranch[m[2]]
		if !ok {
			continue
		}
		palaceBranch, ok := t.palaceBranch[m[1]+"宫"]
		if !ok {
			continue
		}
		if want != palaceBranch {
			c.add("%s坐%s，盘面%s在%s宫", m[1]+"宫", m[2], m[2], want)
		}
	}
	for _, m := range reBranchHasStar.FindAllStringSubmatch(text, -1) {
		want, ok := t.starBranch[m[2]]
		if !ok {
			continue
		}
		if m[1] != want {
			c.add("%s宫见%s，盘面%s在%s宫", m[1], m[2], m[2], want)
		}
	}
	for _, loc := range reMingShenAt.FindAllStringSubmatchIndex(text, -1) {
		role := text[loc[2]:loc[3]]
		got := text[loc[4]:loc[5]]
		// “流年命宫在午宫”说的是流年命宫，不是本命命宫，不能拿去和本命命宫比。
		if role == "命宫" {
			head := []rune(text[:loc[0]])
			if n := len(head); (n >= 2 && string(head[n-2:]) == "流年") ||
				(n >= 3 && (string(head[n-3:]) == "流年的" || string(head[n-3:]) == "流年之")) {
				continue
			}
		}
		want := t.ming
		if role == "身宫" {
			want = t.shen
		}
		if want != "" && got != want {
			c.add("%s在%s宫，盘面%s在%s宫", role, got, role, want)
		}
	}
	if t.ju != "" {
		for _, loc := range reJuNumber.FindAllStringSubmatchIndex(text, -1) {
			if negatedBefore(text, loc[0]) {
				continue
			}
			claim := text[loc[2]:loc[3]] + text[loc[4]:loc[5]] + "局"
			if claim != t.ju {
				c.add("五行局应为%s，输出却写成%s", t.ju, claim)
			}
		}
	}
	for _, loc := range reDaxianRange.FindAllStringSubmatchIndex(text, -1) {
		if negatedBefore(text, loc[2]) {
			continue
		}
		claim := text[loc[2]:loc[3]] + "—" + text[loc[4]:loc[5]]
		if len(t.daxianRanges) > 0 && !t.daxianRanges[claim] {
			c.add("大限没有%s岁这个区间，盘面区间为%s", claim, joinKeys(t.daxianRanges))
		}
	}
	for _, m := range reTwoStarsSamePalace.FindAllStringSubmatch(text, -1) {
		a, okA := t.starBranch[m[1]]
		b, okB := t.starBranch[m[2]]
		if okA && okB && a != b {
			c.add("%s在%s宫、%s在%s宫，并不同宫", m[1], a, m[2], b)
		}
	}
	for _, m := range reStarHuaAtBranch.FindAllStringSubmatch(text, -1) {
		want, ok := t.starBranch[m[1]]
		if !ok {
			continue
		}
		if m[3] != want {
			c.add("%s化%s在%s宫，盘面%s在%s宫", m[1], m[2], m[3], m[1], want)
		}
	}
	for _, m := range reLiuNianPalaceStar.FindAllStringSubmatch(text, -1) {
		palace := m[1]
		star := m[2]
		annualBranch, okAnnual := t.liunianPalaceBranch[palace]
		starBranch, okStar := t.starBranch[star]
		if !okAnnual || !okStar {
			continue
		}
		if starBranch != annualBranch {
			c.add("流年%s宫见%s，盘面%s在%s宫，流年%s宫在%s宫", palace, star, star, starBranch, palace, annualBranch)
		}
	}
	return c.issues()
}

func joinKeys(m map[string]bool) string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	if len(out) > 6 {
		out = out[:6]
	}
	return strings.Join(out, "、")
}

// ---------------------------------------------------------------------------
// 奇门遁甲
// ---------------------------------------------------------------------------

var qiMenPalaceNames = []string{"坎一宫", "坤二宫", "震三宫", "巽四宫", "中五宫", "乾六宫", "兑七宫", "艮八宫", "离九宫"}

type qiMenTruth struct {
	starPalace map[string]string
	doorPalace map[string]string
	godPalace  map[string]string
	poPalaces  map[string]bool
	zhiFuStar  string
	zhiFuAt    string
	zhiShi     string
	zhiShiAt   string
	dun        string
	ju         string
	kong       []string
	horse      string
	horseAt    string
	stemPairs  map[string]bool // 天盘X加地盘Y；用于校验十干克应是否真有这组天地盘干
}

func normalizeQiMenNumeral(s string) string {
	switch s {
	case "一":
		return "1"
	case "二":
		return "2"
	case "三":
		return "3"
	case "四":
		return "4"
	case "五":
		return "5"
	case "六":
		return "6"
	case "七":
		return "7"
	case "八":
		return "8"
	case "九":
		return "9"
	}
	return s
}

func normalizeQiMenPalace(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// "坎宫" / "坎一宫" / "坎1宫" 统一成盘面里的全名。
	runes := []rune(s)
	if len(runes) < 2 || runes[len(runes)-1] != '宫' {
		return ""
	}
	gua := string(runes[0])
	nums := map[string]string{"一": "一", "1": "一", "二": "二", "2": "二", "三": "三", "3": "三",
		"四": "四", "4": "四", "五": "五", "5": "五", "六": "六", "6": "六",
		"七": "七", "7": "七", "八": "八", "8": "八", "九": "九", "9": "九"}
	if len(runes) >= 3 {
		if n, ok := nums[string(runes[1])]; ok {
			return gua + n + "宫"
		}
	}
	switch gua {
	case "坎":
		return "坎一宫"
	case "坤":
		return "坤二宫"
	case "震":
		return "震三宫"
	case "巽":
		return "巽四宫"
	case "中":
		return "中五宫"
	case "乾":
		return "乾六宫"
	case "兑":
		return "兑七宫"
	case "艮":
		return "艮八宫"
	case "离":
		return "离九宫"
	}
	return ""
}

func parseQiMenTruth(facts []schema.Fact) *qiMenTruth {
	t := &qiMenTruth{
		starPalace: make(map[string]string),
		doorPalace: make(map[string]string),
		godPalace:  make(map[string]string),
		poPalaces:  make(map[string]bool),
		stemPairs:  make(map[string]bool),
	}
	for _, f := range factByKeyPrefix(facts, "qimen.palace.") {
		palace := f.Label
		for _, token := range strings.Split(f.Value, "·") {
			token = strings.TrimSpace(token)
			if m := reQiMenStemPair.FindStringSubmatch(token); len(m) == 3 {
				t.stemPairs[m[1]+"加"+m[2]] = true
			}
			switch {
			case containsString(qiMenStars, token):
				t.starPalace[token] = palace
			case containsString(qiMenDoors, token):
				t.doorPalace[token] = palace
			case containsString(qiMenGods, token):
				t.godPalace[normalizeTengShe(token)] = palace
			case token == "门迫":
				t.poPalaces[palace] = true
			}
		}
	}
	if v := factByLabel(facts, "值符"); v != "" {
		if idx := strings.Index(v, "落"); idx > 0 {
			t.zhiFuStar = strings.TrimSpace(v[:idx])
			t.zhiFuAt = normalizeQiMenPalace(strings.TrimSpace(v[idx+len("落"):]))
		}
	}
	if v := factByLabel(facts, "值使"); v != "" {
		if idx := strings.Index(v, "落"); idx > 0 {
			t.zhiShi = strings.TrimSpace(v[:idx])
			t.zhiShiAt = normalizeQiMenPalace(strings.TrimSpace(v[idx+len("落"):]))
		}
	}
	if v := factByLabel(facts, "起局"); v != "" {
		if m := regexp.MustCompile(`(阳遁|阴遁)\s*([一二三四五六七八九1-9])局`).FindStringSubmatch(v); len(m) == 3 {
			t.dun = m[1]
			t.ju = m[2]
		}
	}
	if v := factByLabel(facts, "时空亡"); v != "" {
		t.kong = extractZhi(v)
	}
	if v := factByLabel(facts, "马星"); v != "" {
		if idx := strings.Index(v, "在"); idx > 0 {
			t.horse = strings.TrimSpace(v[:idx])
			t.horseAt = normalizeQiMenPalace(strings.TrimSpace(v[idx+len("在"):]))
		}
	}
	for _, f := range factByKeyPrefix(facts, "qimen.menpo") {
		for _, part := range strings.Split(f.Value, "、") {
			if idx := strings.Index(part, "·"); idx > 0 {
				t.poPalaces[strings.TrimSpace(part[:idx])] = true
			}
		}
	}
	return t
}

var (
	reQiMenStarAt   = regexp.MustCompile(`(天蓬|天芮|天冲|天辅|天禽|天心|天柱|天任|天英)\s*(?:星)?\s*(?:落|在|临|入|居|到)\s*([坎坤震巽中乾兑艮离][一二三四五六七八九1-9]?宫)`)
	reQiMenDoorAt   = regexp.MustCompile(`(休门|生门|伤门|杜门|景门|死门|惊门|开门)\s*(?:落|在|临|入|居|到)\s*([坎坤震巽中乾兑艮离][一二三四五六七八九1-9]?宫)`)
	reQiMenGodAt    = regexp.MustCompile(`(值符|腾蛇|螣蛇|太阴|六合|白虎|玄武|九地|九天)\s*(?:落|在|临|入|居|到)\s*([坎坤震巽中乾兑艮离][一二三四五六七八九1-9]?宫)`)
	reQiMenZhiFu    = regexp.MustCompile(`值符\s*(?:星)?\s*(?:落|在|临|入|居)\s*([坎坤震巽中乾兑艮离][一二三四五六七八九1-9]?宫)`)
	reQiMenZhiShi   = regexp.MustCompile(`值使\s*(?:门)?\s*(?:落|在|临|入|居)\s*([坎坤震巽中乾兑艮离][一二三四五六七八九1-9]?宫)`)
	reQiMenJu       = regexp.MustCompile(`(阳遁|阴遁)\s*([一二三四五六七八九1-9])局`)
	reQiMenHorse    = regexp.MustCompile(`马星\s*(?:在|落|到|临)?\s*([坎坤震巽中乾兑艮离][一二三四五六七八九1-9]?宫)`)
	reQiMenKong     = regexp.MustCompile(`(?:时空亡|空亡|旬空)\s*(?:为|是|在|：|:)?\s*([` + zhiChars + `、，,和与\s]{1,16})`)
	reQiMenPo       = regexp.MustCompile(`([坎坤震巽中乾兑艮离][一二三四五六七八九1-9]?宫)[^。；，\n]{0,6}?(门迫)`)
	reShiGanJia     = regexp.MustCompile(`([` + ganChars + `])(?:加|临|乘)([` + ganChars + `])`)
	reQiMenStemPair = regexp.MustCompile(`天盘([` + ganChars + `])\s*/\s*地盘([` + ganChars + `])`)
)

func auditQiMenFactRoles(text string, facts []schema.Fact) []string {
	t := parseQiMenTruth(facts)
	if len(t.starPalace) == 0 {
		return nil
	}
	c := newIssueCollector()

	for _, m := range reQiMenStarAt.FindAllStringSubmatch(text, -1) {
		want, ok := t.starPalace[m[1]]
		if !ok {
			continue
		}
		got := normalizeQiMenPalace(m[2])
		// 天禽寄坤是通行说法，盘面固定显示在中五宫；两种落宫都接受。
		if m[1] == "天禽" && got == "坤二宫" {
			continue
		}
		if got != "" && got != want {
			c.add("%s落%s，盘面%s在%s", m[1], m[2], m[1], want)
		}
	}
	for _, m := range reQiMenDoorAt.FindAllStringSubmatch(text, -1) {
		want, ok := t.doorPalace[m[1]]
		if !ok {
			continue
		}
		got := normalizeQiMenPalace(m[2])
		if got != "" && got != want {
			c.add("%s落%s，盘面%s在%s", m[1], m[2], m[1], want)
		}
	}
	for _, m := range reQiMenGodAt.FindAllStringSubmatch(text, -1) {
		want, ok := t.godPalace[normalizeTengShe(m[1])]
		if !ok {
			continue
		}
		got := normalizeQiMenPalace(m[2])
		if got != "" && got != want {
			c.add("%s落%s，盘面%s在%s", m[1], m[2], m[1], want)
		}
	}
	for _, m := range reQiMenZhiFu.FindAllStringSubmatch(text, -1) {
		got := normalizeQiMenPalace(m[1])
		if t.zhiFuAt != "" && got != "" && got != t.zhiFuAt {
			c.add("值符应落%s，输出却写成%s", t.zhiFuAt, m[1])
		}
	}
	for _, m := range reQiMenZhiShi.FindAllStringSubmatch(text, -1) {
		got := normalizeQiMenPalace(m[1])
		if t.zhiShiAt != "" && got != "" && got != t.zhiShiAt {
			c.add("值使应落%s，输出却写成%s", t.zhiShiAt, m[1])
		}
	}
	if t.dun != "" {
		for _, loc := range reQiMenJu.FindAllStringSubmatchIndex(text, -1) {
			if negatedBefore(text, loc[0]) {
				continue
			}
			dun := text[loc[2]:loc[3]]
			ju := text[loc[4]:loc[5]]
			// 盘面事实写作「阳遁1局」，模型写成「阳遁一局」是同一个局数，不算错。
			if dun != t.dun || (t.ju != "" && normalizeQiMenNumeral(ju) != normalizeQiMenNumeral(t.ju)) {
				c.add("起局应为%s%s局，输出却写成%s%s局", t.dun, t.ju, dun, ju)
			}
		}
	}
	for _, m := range reQiMenHorse.FindAllStringSubmatch(text, -1) {
		got := normalizeQiMenPalace(m[1])
		if t.horseAt != "" && got != "" && got != t.horseAt {
			c.add("马星在%s，输出却写成%s", t.horseAt, m[1])
		}
	}
	if len(t.kong) > 0 {
		for _, loc := range reQiMenKong.FindAllStringSubmatchIndex(text, -1) {
			if negatedBefore(text, loc[0]) {
				continue
			}
			claim := extractZhi(text[loc[2]:loc[3]])
			if len(claim) == 0 {
				continue
			}
			if !sameStringSet(claim, t.kong) {
				c.add("时空亡为%s，输出却写成%s", strings.Join(t.kong, "、"), strings.Join(claim, "、"))
			}
		}
	}
	for _, loc := range reQiMenPo.FindAllStringSubmatchIndex(text, -1) {
		if negatedBefore(text, loc[4]) {
			continue
		}
		got := normalizeQiMenPalace(text[loc[2]:loc[3]])
		if got == "" {
			continue
		}
		if !t.poPalaces[got] {
			c.add("%s没有门迫，输出却说门迫", got)
		}
	}
	for _, loc := range reShiGanJia.FindAllStringSubmatchIndex(text, -1) {
		if negatedBefore(text, loc[0]) {
			continue
		}
		pair := text[loc[2]:loc[3]] + "加" + text[loc[4]:loc[5]]
		if len(t.stemPairs) > 0 && !t.stemPairs[pair] {
			c.add("盘面没有%s这组天地盘干，不能按十干克应写", pair)
		}
	}
	return c.issues()
}

// ---------------------------------------------------------------------------
// 小六壬
// ---------------------------------------------------------------------------

var xiaoLiuRenNamePattern = `(大安|留连|速喜|赤口|小吉|空亡)`

type xiaoLiuRenTruth struct {
	month, day, hour, final string
}

func parseXiaoLiuRenTruth(facts []schema.Fact) *xiaoLiuRenTruth {
	t := &xiaoLiuRenTruth{}
	if v := factByLabel(facts, "三宫"); v != "" {
		for _, segment := range strings.Split(v, "·") {
			segment = strings.TrimSpace(segment)
			for _, name := range xiaoLiuRenPalaces {
				if !strings.Contains(segment, name) {
					continue
				}
				switch {
				case strings.HasPrefix(segment, "月"):
					t.month = name
				case strings.HasPrefix(segment, "日"):
					t.day = name
				case strings.HasPrefix(segment, "时"):
					t.hour = name
				}
			}
		}
	}
	if v := factByLabel(facts, "落宫"); v != "" {
		for _, name := range xiaoLiuRenPalaces {
			if strings.HasPrefix(v, name) {
				t.final = name
				break
			}
		}
	}
	return t
}

var (
	reXLRMonth = regexp.MustCompile(`月\s*(?:宫|令)?\s*(?:为|是|落|在|：|:)?\s*` + xiaoLiuRenNamePattern)
	reXLRDay   = regexp.MustCompile(`日\s*(?:宫)?\s*(?:为|是|落|在|：|:)?\s*` + xiaoLiuRenNamePattern)
	reXLRHour  = regexp.MustCompile(`时\s*(?:宫|辰)?\s*(?:为|是|落|在|：|:)?\s*` + xiaoLiuRenNamePattern)
	reXLRFinal = regexp.MustCompile(`(?:落宫|最终落宫|落在|落入|落于)\s*(?:为|是|：|:)?\s*` + xiaoLiuRenNamePattern)
)

func auditXiaoLiuRenFactRoles(text string, facts []schema.Fact) []string {
	t := parseXiaoLiuRenTruth(facts)
	if t.month == "" && t.day == "" && t.hour == "" && t.final == "" {
		return nil
	}
	c := newIssueCollector()
	check := func(re *regexp.Regexp, want, label string) {
		if want == "" {
			return
		}
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			if m[1] != want {
				c.add("%s应为%s，输出却写成%s", label, want, m[1])
			}
		}
	}
	check(reXLRMonth, t.month, "月宫")
	check(reXLRDay, t.day, "日宫")
	check(reXLRHour, t.hour, "时宫")
	check(reXLRFinal, t.final, "落宫")
	return c.issues()
}

// ---------------------------------------------------------------------------
// 梅花易数
// ---------------------------------------------------------------------------

type meiHuaTruth struct {
	ben, hu, bian string
	moving        int
	ti, yong      string
	relation      string
	changed       string
}

func parseMeiHuaTruth(facts []schema.Fact) *meiHuaTruth {
	t := &meiHuaTruth{}
	for _, label := range []string{"本卦", "互卦", "变卦"} {
		v := factByLabel(facts, label)
		for _, h := range allHexagramNames() {
			if strings.HasPrefix(v, h) {
				switch label {
				case "本卦":
					t.ben = h
				case "互卦":
					t.hu = h
				case "变卦":
					t.bian = h
				}
				break
			}
		}
	}
	if v := factByLabel(facts, "动爻"); v != "" {
		for i, label := range []string{"一", "二", "三", "四", "五", "六"} {
			if strings.Contains(v, "第"+label+"爻") || strings.Contains(v, "第"+strconv.Itoa(i+1)+"爻") {
				t.moving = i + 1
				break
			}
		}
	}
	if v := factByLabel(facts, "体用"); v != "" {
		for _, name := range []string{"乾", "兑", "离", "震", "巽", "坎", "艮", "坤"} {
			if strings.Contains(v, "体卦"+name) {
				t.ti = name
			}
			if strings.Contains(v, "用卦"+name) {
				t.yong = name
			}
		}
	}
	t.relation = factByLabel(facts, "体用关系")
	t.changed = factByLabel(facts, "变卦关系")
	return t
}

func allHexagramNames() []string {
	hexes := liuyao.AllHexagrams()
	out := make([]string, 0, len(hexes))
	for _, h := range hexes {
		out = append(out, h.Name)
	}
	// 长的在前，避免“泽雷随”被更短的别名抢先匹配。
	sort.Slice(out, func(i, j int) bool { return runeLen(out[i]) > runeLen(out[j]) })
	return out
}

var (
	reMeiHuaRole     = regexp.MustCompile(`(本卦|互卦|变卦|之卦)\s*(?:为|是|即|：|:)?\s*(` + strings.Join(allHexagramNames(), "|") + `)`)
	reMeiHuaMoving   = regexp.MustCompile(`第\s*([一二三四五六1-6])\s*爻\s*(?:动|发动)`)
	reMeiHuaTi       = regexp.MustCompile(`体卦\s*(?:为|是|：|:)?\s*([乾兑离震巽坎艮坤])`)
	reMeiHuaYong     = regexp.MustCompile(`用卦\s*(?:为|是|：|:)?\s*([乾兑离震巽坎艮坤])`)
	reMeiHuaRelation = regexp.MustCompile(`(体用比和|体生用|用生体|体克用|用克体|变生体|体生变|体克变|变克体|体变比和)`)
)

func auditMeiHuaFactRoles(text string, facts []schema.Fact) []string {
	t := parseMeiHuaTruth(facts)
	if t.ben == "" {
		return nil
	}
	c := newIssueCollector()

	for _, m := range reMeiHuaRole.FindAllStringSubmatch(text, -1) {
		got := m[2]
		want := t.ben
		role := m[1]
		switch role {
		case "互卦":
			want = t.hu
		case "变卦", "之卦":
			want = t.bian
		}
		if want != "" && got != want {
			c.add("%s应为%s，输出却写成%s", role, want, got)
		}
	}
	if t.moving > 0 {
		for _, m := range reMeiHuaMoving.FindAllStringSubmatch(text, -1) {
			pos := yaoPositions[normalizeYao(m[1])+"爻"]
			if pos != 0 && pos != t.moving {
				c.add("动爻应为第%d爻，输出却写成第%d爻", t.moving, pos)
			}
		}
	}
	if t.ti != "" {
		for _, m := range reMeiHuaTi.FindAllStringSubmatch(text, -1) {
			if m[1] != t.ti {
				c.add("体卦应为%s，输出却写成%s", t.ti, m[1])
			}
		}
	}
	if t.yong != "" {
		for _, m := range reMeiHuaYong.FindAllStringSubmatch(text, -1) {
			if m[1] != t.yong {
				c.add("用卦应为%s，输出却写成%s", t.yong, m[1])
			}
		}
	}
	if t.relation != "" || t.changed != "" {
		allowed := map[string]bool{}
		for _, v := range []string{t.relation, t.changed} {
			if v != "" {
				allowed[v] = true
			}
		}
		for _, loc := range reMeiHuaRelation.FindAllStringSubmatchIndex(text, -1) {
			if negatedBefore(text, loc[0]) {
				continue
			}
			claim := text[loc[2]:loc[3]]
			if !allowed[claim] {
				c.add("体用与变卦关系写%s，盘面为%s", claim, strings.Join([]string{t.relation, t.changed}, "、"))
			}
		}
	}
	return c.issues()
}

func normalizeYao(s string) string {
	switch s {
	case "1", "一":
		return "初"
	case "2", "二":
		return "二"
	case "3", "三":
		return "三"
	case "4", "四":
		return "四"
	case "5", "五":
		return "五"
	case "6", "六":
		return "上"
	}
	return s
}

func matchHexagramPrefix(s string) string {
	s = strings.TrimSpace(s)
	for _, name := range allHexagramNames() {
		if strings.HasPrefix(s, name) {
			return name
		}
	}
	return ""
}
