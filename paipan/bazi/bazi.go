// Package bazi 实现子平法（八字四柱）的确定性排盘。
//
// 口径说明（写入盘面 school 字段，供审计与解读引用）：
//   - 年柱以立春换年，月柱以节换月（复用 calendar 包的交节精度）。
//   - 晚子时（23:00—23:59）日柱归次日，与 ziwei 包同一口径。
//   - 十神、藏干（本气/中气/余气）、纳音、十二长生按《渊海子平》通行表。
//   - 身强弱用「得令 + 得地 + 得势」三合打分，属可复现的粗算口径；
//     用神取法默认扶抑派，调候作提示不作定论——格局用神的精细之争不在引擎裁决。
//   - 大运起法：阳年男、阴年女顺行，阴年男、阳年女逆行；三日折一年、
//     一日折四月、一个时辰折十日，交节时刻精确到秒。
//
// 本包只依赖 calendar 与 schema，不依赖其它术数包；测试用 lunar-go 的
// EightChar 做独立实现交叉对拍。
package bazi

import (
	"fmt"
	"strings"
	"time"

	"github.com/huayuehua15-netizen/mingyun/paipan/calendar"
)

// Version 八字引擎版本。
const Version = "bazi-1.0.0"

// Input 排盘输入。日期时间格式与 ziwei 保持一致，降低前端与接入门槛。
type Input struct {
	Question     string
	Gender       string // male / female（大运顺逆必需）
	CalendarType string // solar（默认）或 lunar
	BirthDate    string // YYYY-MM-DD
	BirthTime    string // HH:MM[:SS]
	IsLeapMonth  bool
	School       map[string]string
}

// BirthOptions 时区/真太阳时选项，与 ziwei.BirthOptions 对齐。
type BirthOptions struct {
	Location         *time.Location
	Longitude        float64
	HasLongitude     bool
	UseTrueSolarTime bool
}

// Birth 归一化后的出生信息。
type Birth struct {
	SolarTime     time.Time
	LunarDate     string
	YearGanZhi    string
	LateZi        bool
	TrueSolarUsed bool
}

// CangGan 地支藏干之一。
type CangGan struct {
	Gan     string `json:"gan"`
	WuXing  string `json:"wu_xing"`
	ShiShen string `json:"shi_shen"`
	Tier    string `json:"tier"` // 本气 / 中气 / 余气
}

// Pillar 一柱。
type Pillar struct {
	Label      string    `json:"label"` // 年柱/月柱/日柱/时柱
	Gan        string    `json:"gan"`
	Zhi        string    `json:"zhi"`
	GanZhi     string    `json:"gan_zhi"`
	GanShiShen string    `json:"gan_shi_shen"` // 日柱天干为「日主」
	ZhiShiShen string    `json:"zhi_shi_shen"` // 本气十神
	CangGan    []CangGan `json:"cang_gan"`
	NaYin      string    `json:"nayin"`
	DiShi      string    `json:"di_shi"` // 十二长生（对日主；日柱为「日元」）
}

// DaYun 一步大运。
type DaYun struct {
	Index      int    `json:"index"`
	GanZhi     string `json:"gan_zhi"`
	Gan        string `json:"gan"`
	Zhi        string `json:"zhi"`
	GanShiShen string `json:"gan_shi_shen"`
	ZhiShiShen string `json:"zhi_shi_shen"`
	DiShi      string `json:"di_shi"`
	StartAge   int    `json:"start_age"`  // 虚岁起运
	StartYear  int    `json:"start_year"` // 公历起运年
	EndYear    int    `json:"end_year"`
}

// ShenSha 命局神煞（以日干、日支、年支三系查法）。
type ShenSha struct {
	Name string `json:"name"`
	Zhi  string `json:"zhi"`    // 所落地支
	Pil  string `json:"pillar"` // 在哪一柱（年/月/日/时）
	Kind string `json:"kind"`   // 吉 / 凶 / 中性
}

// Payload 八字盘面。
type Payload struct {
	Question      string    `json:"question,omitempty"`
	Gender        string    `json:"gender"`
	CalendarType  string    `json:"calendar_type"`
	BirthDate     string    `json:"birth_date"`
	BirthTime     string    `json:"birth_time"`
	LunarDate     string    `json:"lunar_date"`
	SolarDate     string    `json:"solar_date"`
	TrueSolarUsed bool      `json:"true_solar_used,omitempty"`
	Pillars       [4]Pillar `json:"pillars"`

	DayMaster       string `json:"day_master"`
	DayMasterWuXing string `json:"day_master_wu_xing"`

	WuXingCount map[string]int `json:"wu_xing_count"` // 干支主气八字统计

	Strength Strength  `json:"strength"`  // 得令得地得势与档位
	GeJu     GeJu      `json:"ge_ju"`     // 月令格局（正八格口径）
	YongShen YongShen  `json:"yong_shen"` // 扶抑用神参考
	TaiYuan  string    `json:"tai_yuan"`  // 胎元
	MingGong string    `json:"ming_gong"` // 命宫干支
	ShenGong string    `json:"shen_gong"` // 身宫干支
	ShenSha  []ShenSha `json:"shen_sha"`
	QiYun    QiYun     `json:"qi_yun"`
	DaYun    []DaYun   `json:"da_yun"`

	School map[string]string `json:"school,omitempty"`
}

// Strength 日主强弱三合口径。
type Strength struct {
	DeLing bool     `json:"de_ling"` // 月令生我同我
	DeDi   int      `json:"de_di"`   // 四支通根计数（比劫/印 本气根）
	DeShi  int      `json:"de_shi"`  // 天干帮扶数（年月时干）
	Score  int      `json:"score"`
	Tier   string   `json:"tier"` // 身强 / 偏旺 / 中和 / 偏弱 / 身弱
	Basis  []string `json:"basis"`
}

// GeJu 以月令本气定格的正八格口径；比劫月令看透干。
type GeJu struct {
	Name  string `json:"name"`
	Basis string `json:"basis"`
}

// YongShen 扶抑法用神参考（附调候提示）。
type YongShen struct {
	Fuyi    []string `json:"fuyi"`    // 扶抑喜用五行
	Tiaohou string   `json:"tiaohou"` // 调候提示（寒暖燥湿）
	Method  string   `json:"method"`  // 取法说明
}

// QiYun 起运信息。
type QiYun struct {
	Forward   bool   `json:"forward"` // true 顺行
	BaseTerm  string `json:"base_term"`
	Days      string `json:"days"`      // 距节天数（保留一位小数）
	StartAge  int    `json:"start_age"` // 虚岁起运
	StartYear int    `json:"start_year"`
}

// Summary 一行摘要。
func (p Payload) Summary() string {
	return fmt.Sprintf("八字 · %s日主（%s） · %s %s %s %s",
		p.DayMaster, p.Strength.Tier,
		p.Pillars[0].GanZhi, p.Pillars[1].GanZhi, p.Pillars[2].GanZhi, p.Pillars[3].GanZhi)
}

// ---- 核心表 ----

// wuXingGan 天干五行名。
var wuXingGan = [10]string{"木", "木", "火", "火", "土", "土", "金", "金", "水", "水"}

// shiShenNames 十神名。索引由 (关系, 阴阳同异) 决定，见 shiShen()。
var (
	// 同我：比肩/劫才；我生：食神/伤官；我克：偏财/正财；克我：七杀/正官；生我：偏印/正印。
	// pair=true 表示阳阴同性与日主一致。
	shiShenTable = [5][2]string{
		{"比肩", "劫财"},
		{"食神", "伤官"},
		{"偏财", "正财"},
		{"七杀", "正官"},
		{"偏印", "正印"},
	}
)

// cangGanTable 地支藏干（本气、中气、余气），按《渊海子平》通行表。
// 每项为 [天干序, 层级]，层级 0=本气 1=中气 2=余气。
var cangGanTable = [12][]struct {
	gan  calendar.Gan
	tier string
}{
	{{calendar.GanGui, "本气"}}, // 子
	{{calendar.GanJi, "本气"}, {calendar.GanGui, "中气"}, {calendar.GanXin, "余气"}},  // 丑
	{{calendar.GanJia, "本气"}, {calendar.GanBing, "中气"}, {calendar.GanWu, "余气"}}, // 寅
	{{calendar.GanYi, "本气"}}, // 卯
	{{calendar.GanWu, "本气"}, {calendar.GanYi, "中气"}, {calendar.GanGui, "余气"}},    // 辰
	{{calendar.GanBing, "本气"}, {calendar.GanGeng, "中气"}, {calendar.GanWu, "余气"}}, // 巳
	{{calendar.GanDing, "本气"}, {calendar.GanJi, "中气"}},                           // 午
	{{calendar.GanJi, "本气"}, {calendar.GanDing, "中气"}, {calendar.GanYi, "余气"}},   // 未
	{{calendar.GanGeng, "本气"}, {calendar.GanRen, "中气"}, {calendar.GanWu, "余气"}},  // 申
	{{calendar.GanXin, "本气"}}, // 酉
	{{calendar.GanWu, "本气"}, {calendar.GanXin, "中气"}, {calendar.GanDing, "余气"}}, // 戌
	{{calendar.GanRen, "本气"}, {calendar.GanJia, "中气"}},                          // 亥
}

// shiShen 返回其他天干相对日主的十神。
func shiShen(day, other calendar.Gan) string {
	dw, ow := day.WuXing(), other.WuXing()
	rel := -1
	switch {
	case ow == dw:
		rel = 0 // 同我
	case dw.Generates(ow):
		rel = 1 // 我生
	case dw.Overcomes(ow):
		rel = 2 // 我克
	case ow.Overcomes(dw):
		rel = 3 // 克我
	case ow.Generates(dw):
		rel = 4 // 生我
	}
	if rel < 0 {
		return "?"
	}
	if day.YinYang() == other.YinYang() {
		return shiShenTable[rel][0]
	}
	return shiShenTable[rel][1]
}

// changShengStart 各日干十二长生起点（长生所在地支）。阳干顺行，阴干逆行。
var changShengStart = [10]calendar.Zhi{
	calendar.ZhiHai,  // 甲
	calendar.ZhiWu,   // 乙
	calendar.ZhiYin,  // 丙
	calendar.ZhiYou,  // 丁
	calendar.ZhiYin,  // 戊
	calendar.ZhiYou,  // 己
	calendar.ZhiSi,   // 庚
	calendar.ZhiZi,   // 辛
	calendar.ZhiShen, // 壬
	calendar.ZhiMao,  // 癸
}

// diShiNames 十二长生顺序。
var diShiNames = [12]string{"长生", "沐浴", "冠带", "临官", "帝旺", "衰", "病", "死", "墓", "绝", "胎", "养"}

// diShi 返回日干在地支的十二长生状态。
func diShi(day calendar.Gan, zhi calendar.Zhi) string {
	start := changShengStart[day]
	step := int(zhi) - int(start)
	if day%2 == 1 { // 阴干逆行
		step = int(start) - int(zhi)
	}
	step = calendar.Mod(step, 12)
	return diShiNames[step]
}

// wuHuDunGan 五虎遁：由年干推某地支宫的天干（寅月起）。
func wuHuDunGan(year calendar.Gan, zhi calendar.Zhi) calendar.Gan {
	// 甲己之年丙作首，乙庚之岁戊为头，丙辛必定寻庚起，丁壬壬位顺行流，戊癸甲寅之上好追求。
	startGan := [5]calendar.Gan{calendar.GanBing, calendar.GanWu, calendar.GanGeng, calendar.GanRen, calendar.GanJia}
	yinGan := startGan[int(year)%5]
	offset := calendar.Mod(int(zhi)-int(calendar.ZhiYin), 12)
	return calendar.Gan(calendar.Mod(int(yinGan)+offset, 10))
}

// wuShuDunGan 五鼠遁：由日干推时干（子时起）。
func wuShuDunGan(day calendar.Gan, zhi calendar.Zhi) calendar.Gan {
	startGan := [5]calendar.Gan{calendar.GanJia, calendar.GanBing, calendar.GanWu, calendar.GanGeng, calendar.GanRen}
	ziGan := startGan[int(day)%5]
	return calendar.Gan(calendar.Mod(int(ziGan)+int(zhi), 10))
}

// ---- 出生解析 ----

// normalizeGender 与 ziwei 同口径，另支持乾/坤。
func normalizeGender(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "male", "m", "男", "乾":
		return "male", nil
	case "female", "f", "女", "坤":
		return "female", nil
	default:
		return "", fmt.Errorf("gender 必须是 male 或 female")
	}
}

// ---- 对外公开的审计辅助（apps/api 的事实校验用） ----

// ShiShenFor 供审计核对「某干支对日主的十神」是否正确。
// 任一干名非法时返回空串。
func ShiShenFor(dayGan, otherGan string) string {
	d, err1 := calendar.ParseGan(dayGan)
	o, err2 := calendar.ParseGan(otherGan)
	if err1 != nil || err2 != nil {
		return ""
	}
	return shiShen(d, o)
}

// BranchPrimaryGan 返回地支本气藏干名（如 午→丁）。非法地支返回空串。
func BranchPrimaryGan(zhi string) string {
	z, err := calendar.ParseZhi(zhi)
	if err != nil {
		return ""
	}
	return cangGanTable[z][0].gan.String()
}

// IsShiShenName 判断字符串是否为十神名（含「日主」）。
func IsShiShenName(s string) bool {
	switch s {
	case "比肩", "劫财", "食神", "伤官", "偏财", "正财", "七杀", "正官", "偏印", "正印", "日主":
		return true
	}
	return false
}
