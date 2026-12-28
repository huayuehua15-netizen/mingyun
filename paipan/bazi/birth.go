package bazi

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	lunar "github.com/6tail/lunar-go/calendar"

	"github.com/huayuehua15-netizen/mingyun/paipan/calendar"
)

// ParseBirth 归一化出生信息，与 ziwei.ParseBirth 同口径：
// 农历先转公历；23 点晚子时日柱归次日；可选真太阳时校正。
func ParseBirth(in Input, opt BirthOptions) (Birth, error) {
	loc := opt.Location
	if loc == nil {
		loc = time.Local
	}
	if strings.TrimSpace(in.BirthDate) == "" || strings.TrimSpace(in.BirthTime) == "" {
		return Birth{}, fmt.Errorf("出生日期与出生时刻不能为空")
	}
	y, m, d, err := parseDate(in.BirthDate)
	if err != nil {
		return Birth{}, err
	}
	hour, minute, second, err := parseClock(in.BirthTime)
	if err != nil {
		return Birth{}, err
	}

	calendarType := strings.ToLower(strings.TrimSpace(in.CalendarType))
	if calendarType == "" {
		calendarType = "solar"
	}
	if calendarType != "solar" && calendarType != "lunar" {
		return Birth{}, fmt.Errorf("calendar_type 只能是 solar 或 lunar")
	}

	var solarTime time.Time
	if calendarType == "solar" {
		check := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
		if check.Year() != y || int(check.Month()) != m || check.Day() != d {
			return Birth{}, fmt.Errorf("公历日期不存在：%04d-%02d-%02d", y, m, d)
		}
		solarTime = time.Date(y, time.Month(m), d, hour, minute, second, 0, loc)
	} else {
		month := m
		if in.IsLeapMonth {
			month = -month
		}
		l, err := newLunarSafe(y, month, d, hour, minute, second)
		if err != nil {
			return Birth{}, err
		}
		s := l.GetSolar()
		solarTime = time.Date(s.GetYear(), time.Month(s.GetMonth()), s.GetDay(), hour, minute, second, 0, loc)
	}

	trueSolar := false
	if opt.UseTrueSolarTime && opt.HasLongitude {
		_, offset := solarTime.Zone()
		solarTime = calendar.TrueSolarTime(solarTime, opt.Longitude, float64(offset)/3600)
		trueSolar = true
	}

	// 晚子时不推移日期本身：日柱换日交给 calendar 的 ZiChu 口径处理，
	// 起运折数必须按原始出生时刻数到交节，两者基准不同，各有其礼。
	lateZi := solarTime.Hour() == 23

	l := lunar.NewLunarFromSolar(lunar.NewSolar(
		solarTime.Year(), int(solarTime.Month()), solarTime.Day(),
		solarTime.Hour(), solarTime.Minute(), solarTime.Second()))
	yearGZ := l.GetYearInGanZhi()
	_, err = calendar.ParseGan(string([]rune(yearGZ)[0]))
	if err != nil {
		return Birth{}, fmt.Errorf("解析生年天干: %w", err)
	}

	return Birth{
		SolarTime:     solarTime,
		LunarDate:     fmt.Sprintf("%s年 %s月%s", yearGZ, l.GetMonthInChinese(), l.GetDayInChinese()),
		YearGanZhi:    yearGZ,
		LateZi:        lateZi,
		TrueSolarUsed: trueSolar,
	}, nil
}

func parseDate(s string) (int, int, int, error) {
	parts := strings.Split(strings.TrimSpace(s), "-")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("出生日期格式应为 YYYY-MM-DD")
	}
	y, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	d, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, 0, 0, fmt.Errorf("出生日期格式应为 YYYY-MM-DD")
	}
	if y < 1900 || y > 2100 || m < 1 || m > 12 || d < 1 || d > 31 {
		return 0, 0, 0, fmt.Errorf("出生日期超出支持范围（1900—2100）")
	}
	return y, m, d, nil
}

func parseClock(s string) (int, int, int, error) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, 0, 0, fmt.Errorf("出生时刻格式应为 HH:MM 或 HH:MM:SS")
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	sec := 0
	var err3 error
	if len(parts) == 3 {
		sec, err3 = strconv.Atoi(parts[2])
	}
	if err1 != nil || err2 != nil || err3 != nil || h < 0 || h > 23 || m < 0 || m > 59 || sec < 0 || sec > 59 {
		return 0, 0, 0, fmt.Errorf("出生时刻非法")
	}
	return h, m, sec, nil
}

func newLunarSafe(year, month, day, hour, minute, second int) (l *lunar.Lunar, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("农历日期非法: %v", r)
		}
	}()
	return lunar.NewLunar(year, month, day, hour, minute, second), nil
}
