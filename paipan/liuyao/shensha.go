package liuyao

import (
	"strings"

	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

// 常用神煞按日干/日支取。六爻一卦多断里，驿马看移动、桃花看人缘感情、
// 天乙看贵人、文昌看考试文书、羊刃看急躁伤损、华盖看孤高艺术、将星看
// 主事与气场、劫煞灾煞看突发阻力。它们和六亲、六神、爻位一样是盘面取象
// 的抓手，但必须由引擎按日辰算好再交给模型，不能让模型临时编。
var (
	shenShaYiMa = map[string]string{
		"申": "寅", "子": "寅", "辰": "寅",
		"寅": "申", "午": "申", "戌": "申",
		"巳": "亥", "酉": "亥", "丑": "亥",
		"亥": "巳", "卯": "巳", "未": "巳",
	}
	shenShaTaoHua = map[string]string{
		"申": "酉", "子": "酉", "辰": "酉",
		"寅": "卯", "午": "卯", "戌": "卯",
		"巳": "午", "酉": "午", "丑": "午",
		"亥": "子", "卯": "子", "未": "子",
	}
	shenShaHuaGai = map[string]string{
		"申": "辰", "子": "辰", "辰": "辰",
		"寅": "戌", "午": "戌", "戌": "戌",
		"巳": "丑", "酉": "丑", "丑": "丑",
		"亥": "未", "卯": "未", "未": "未",
	}
	shenShaJiangXing = map[string]string{
		"申": "子", "子": "子", "辰": "子",
		"寅": "午", "午": "午", "戌": "午",
		"巳": "酉", "酉": "酉", "丑": "酉",
		"亥": "卯", "卯": "卯", "未": "卯",
	}
	shenShaJieSha = map[string]string{
		"申": "巳", "子": "巳", "辰": "巳",
		"寅": "亥", "午": "亥", "戌": "亥",
		"巳": "寅", "酉": "寅", "丑": "寅",
		"亥": "申", "卯": "申", "未": "申",
	}
	shenShaZaiSha = map[string]string{
		"申": "午", "子": "午", "辰": "午",
		"寅": "子", "午": "子", "戌": "子",
		"巳": "卯", "酉": "卯", "丑": "卯",
		"亥": "酉", "卯": "酉", "未": "酉",
	}
	shenShaGuiRen = map[string][2]string{
		"甲": {"丑", "未"}, "戊": {"丑", "未"}, "庚": {"丑", "未"},
		"乙": {"子", "申"}, "己": {"子", "申"},
		"丙": {"亥", "酉"}, "丁": {"亥", "酉"},
		"壬": {"卯", "巳"}, "癸": {"卯", "巳"},
		"辛": {"寅", "午"},
	}
	shenShaWenChang = map[string]string{
		"甲": "巳", "乙": "午", "丙": "申", "丁": "酉", "戊": "申",
		"己": "酉", "庚": "亥", "辛": "子", "壬": "寅", "癸": "卯",
	}
	shenShaYangRen = map[string]string{
		"甲": "卯", "乙": "寅", "丙": "午", "丁": "巳", "戊": "午",
		"己": "巳", "庚": "酉", "辛": "申", "壬": "子", "癸": "亥",
	}
)

func shenShaFact(p Payload) (schema.Fact, bool) {
	runes := []rune(p.DayGanZhi)
	if len(runes) != 2 {
		return schema.Fact{}, false
	}
	dayGan, dayZhi := string(runes[0]), string(runes[1])

	posByZhi := make(map[string][]int, 12)
	for _, line := range p.Lines {
		posByZhi[line.Zhi] = append(posByZhi[line.Zhi], line.Position)
	}
	place := func(zhi string) string {
		positions := posByZhi[zhi]
		if len(positions) == 0 {
			return zhi + "（不上卦）"
		}
		labels := make([]string, 0, len(positions))
		for _, pos := range positions {
			labels = append(labels, yaoLabel(pos))
		}
		return zhi + "（" + strings.Join(labels, "、") + "）"
	}

	parts := make([]string, 0, 10)
	if v, ok := shenShaYiMa[dayZhi]; ok {
		parts = append(parts, "驿马在"+place(v))
	}
	if v, ok := shenShaTaoHua[dayZhi]; ok {
		parts = append(parts, "桃花在"+place(v))
	}
	if v, ok := shenShaHuaGai[dayZhi]; ok {
		parts = append(parts, "华盖在"+place(v))
	}
	if v, ok := shenShaJiangXing[dayZhi]; ok {
		parts = append(parts, "将星在"+place(v))
	}
	if v, ok := shenShaJieSha[dayZhi]; ok {
		parts = append(parts, "劫煞在"+place(v))
	}
	if v, ok := shenShaZaiSha[dayZhi]; ok {
		parts = append(parts, "灾煞在"+place(v))
	}
	if pair, ok := shenShaGuiRen[dayGan]; ok {
		parts = append(parts, "天乙贵人在"+place(pair[0])+"、"+place(pair[1]))
	}
	if v, ok := shenShaWenChang[dayGan]; ok {
		parts = append(parts, "文昌在"+place(v))
	}
	if v, ok := shenShaYangRen[dayGan]; ok {
		parts = append(parts, "羊刃在"+place(v))
	}
	if len(parts) == 0 {
		return schema.Fact{}, false
	}
	return schema.Fact{
		Key:    "liuyao.shensha",
		Label:  "神煞",
		Value:  "按日辰" + p.DayGanZhi + "取：" + strings.Join(parts, "；"),
		Anchor: "/payload/day_gan_zhi",
		Weight: schema.WeightCore,
	}, true
}
