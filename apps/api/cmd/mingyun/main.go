package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // 内嵌时区库，容器里没有 tzdata 也能解析 Asia/Shanghai
	"unicode"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/ai"
	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/entropy"
	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/httpapi"
	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/store"
	"github.com/huayuehua15-netizen/mingyun/paipan/bazi"
	"github.com/huayuehua15-netizen/mingyun/paipan/calendar"
	"github.com/huayuehua15-netizen/mingyun/paipan/daliuren"
	"github.com/huayuehua15-netizen/mingyun/paipan/liuyao"
	"github.com/huayuehua15-netizen/mingyun/paipan/meihua"
	"github.com/huayuehua15-netizen/mingyun/paipan/qimen"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
	"github.com/huayuehua15-netizen/mingyun/paipan/xiaoliuren"
	"github.com/huayuehua15-netizen/mingyun/paipan/ziwei"
)

// version 由构建时注入，默认开发版本。
var version = "0.1.0-dev"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "version":
		fmt.Printf("mingyun %s\n", version)
	case "calendar":
		if err := runCalendar(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "错误:", err)
			os.Exit(1)
		}
	case "paipan":
		if err := runPaipan(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "错误:", err)
			os.Exit(1)
		}
	case "serve":
		if err := runServe(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "错误:", err)
			os.Exit(1)
		}
	case "migrate":
		if err := runMigrate(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "错误:", err)
			os.Exit(1)
		}
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "未知子命令: %s\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `mingyun — 命云排盘引擎

用法:
  mingyun version                    输出版本
  mingyun calendar [参数]            计算历法上下文（干支、节气、月将、旬空）
  mingyun paipan [参数]              六术排盘，输出盘面 JSON
  mingyun serve [参数]               启动 HTTP 服务
  mingyun migrate [参数]             把旧 charts.json 并入 SQLite 并报告结果

历法参数（calendar / paipan 通用）:
  -date string        公历日期 YYYY-MM-DD，默认今天
  -time string        本地时间 HH:MM，默认 00:00
  -tz string          IANA 时区，默认 Asia/Shanghai
  -lon float         东经度数，默认 120（东八区中央经线）
  -true-solar bool   启用真太阳时，默认 true
  -boundary string    日界规则 zi_chu | zi_zheng，默认 zi_chu

paipan 参数:
  -method string      术数：liuyao | daliuren | ziwei | xiaoliuren | meihua | qimen | bazi
  -question string    所问之事
  -numbers string     梅花报数，逗号分隔：3,4 或 3,4,5
  -lines string       六爻，自下而上，逗号分隔：少阳,少阴,老阳,老阴
  -coins string       六组铜钱，逗号分隔，每组三位，1 为背：111,110,100,000,111,100
  -summary            只打印一行摘要，不输出完整 JSON

紫微参数:
  -gender string      性别：male / female
  -calendar string    历法：solar / lunar，默认 solar
  -birth-date string  出生日期 YYYY-MM-DD
  -birth-time string  出生时刻 HH:MM
  -leap-month        农历闰月
  -leap-policy string 闰月策略 as_this_month | as_next_month
`)
}

// calendarOptions 历法子命令共用的参数。
type calendarOptions struct {
	date      string
	clock     string
	tz        string
	lon       float64
	trueSolar bool
	boundary  string
}

func (o *calendarOptions) register(fs *flag.FlagSet) {
	fs.StringVar(&o.date, "date", "", "公历日期 YYYY-MM-DD")
	fs.StringVar(&o.clock, "time", "00:00", "本地时间 HH:MM")
	fs.StringVar(&o.tz, "tz", "Asia/Shanghai", "IANA 时区")
	fs.Float64Var(&o.lon, "lon", 120, "东经度数")
	fs.BoolVar(&o.trueSolar, "true-solar", true, "启用真太阳时")
	fs.StringVar(&o.boundary, "boundary", "zi_chu", "日界规则 zi_chu | zi_zheng")
}

func (o *calendarOptions) build() (calendar.Context, error) {
	loc, err := time.LoadLocation(o.tz)
	if err != nil {
		return calendar.Context{}, fmt.Errorf("加载时区 %q: %w", o.tz, err)
	}
	if o.date == "" {
		o.date = time.Now().In(loc).Format("2006-01-02")
	}
	at, err := time.ParseInLocation("2006-01-02 15:04", o.date+" "+o.clock, loc)
	if err != nil {
		return calendar.Context{}, fmt.Errorf("解析日期时间: %w", err)
	}
	db, err := calendar.ParseDayBoundary(o.boundary)
	if err != nil {
		return calendar.Context{}, err
	}
	cal, err := calendar.Build(calendar.Request{
		At:               at,
		Longitude:        o.lon,
		HasLongitude:     true,
		UseTrueSolarTime: o.trueSolar,
		DayBoundary:      db,
	})
	if err != nil {
		return calendar.Context{}, err
	}
	return cal, nil
}

func runCalendar(args []string) error {
	fs := flag.NewFlagSet("calendar", flag.ContinueOnError)
	var opts calendarOptions
	opts.register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}

	cal, err := opts.build()
	if err != nil {
		return err
	}
	return encodeJSON(cal)
}

func runPaipan(args []string) error {
	fs := flag.NewFlagSet("paipan", flag.ContinueOnError)
	var opts calendarOptions
	opts.register(fs)
	method := fs.String("method", "liuyao", "术数：liuyao | daliuren | ziwei | xiaoliuren | meihua | qimen | bazi")
	question := fs.String("question", "", "所问之事")
	lines := fs.String("lines", "", "六爻：少阳,少阴,老阳,老阴")
	coins := fs.String("coins", "", "六组铜钱：111,110,100,000,111,100")
	numbers := fs.String("numbers", "", "梅花报数：3,4 或 3,4,5")
	summary := fs.Bool("summary", false, "只打印摘要")
	gender := fs.String("gender", "", "紫微性别：male / female")
	calendarType := fs.String("calendar", "solar", "紫微历法：solar / lunar")
	birthDate := fs.String("birth-date", "", "紫微出生日期 YYYY-MM-DD")
	birthTime := fs.String("birth-time", "", "紫微出生时刻 HH:MM")
	leapMonth := fs.Bool("leap-month", false, "紫微农历闰月")
	leapPolicy := fs.String("leap-policy", "as_this_month", "紫微闰月策略 as_this_month | as_next_month")
	if err := fs.Parse(args); err != nil {
		return err
	}

	var chart schema.Chart
	var err error
	switch *method {
	case "liuyao":
		chart, err = castCLILiuYao(opts, *question, *lines, *coins)
	case "daliuren":
		cal, calErr := opts.build()
		if calErr != nil {
			return calErr
		}
		chart, err = daliuren.Cast(daliuren.Input{Question: *question}, cal)
	case "xiaoliuren":
		cal, calErr := opts.build()
		if calErr != nil {
			return calErr
		}
		chart, err = xiaoliuren.Cast(xiaoliuren.Input{Question: *question}, cal)
	case "meihua":
		cal, calErr := opts.build()
		if calErr != nil {
			return calErr
		}
		in := meihua.Input{Question: *question, Mode: meihua.ModeTime}
		if strings.TrimSpace(*numbers) != "" {
			in.Mode = meihua.ModeNumbers
			for _, s := range splitList(*numbers) {
				n, convErr := strconv.Atoi(s)
				if convErr != nil || n <= 0 {
					return fmt.Errorf("非法报数 %q", s)
				}
				in.Numbers = append(in.Numbers, n)
			}
		}
		chart, err = meihua.Cast(in, cal)
	case "qimen":
		cal, calErr := opts.build()
		if calErr != nil {
			return calErr
		}
		chart, err = qimen.Cast(qimen.Input{Question: *question}, cal)
	case "bazi":
		loc, locErr := time.LoadLocation(opts.tz)
		if locErr != nil {
			return fmt.Errorf("加载时区 %q: %w", opts.tz, locErr)
		}
		birth, birthErr := bazi.ParseBirth(bazi.Input{
			Gender:       *gender,
			CalendarType: *calendarType,
			BirthDate:    *birthDate,
			BirthTime:    *birthTime,
			IsLeapMonth:  *leapMonth,
		}, bazi.BirthOptions{
			Location:         loc,
			Longitude:        opts.lon,
			HasLongitude:     true,
			UseTrueSolarTime: opts.trueSolar,
		})
		if birthErr != nil {
			return birthErr
		}
		db, dbErr := calendar.ParseDayBoundary(opts.boundary)
		if dbErr != nil {
			return dbErr
		}
		// bazi.ParseBirth 不推移日期本身，晚子时换日交给 ZiChu 历法口径。
		cal, calErr := calendar.Build(calendar.Request{
			At:          birth.SolarTime,
			DayBoundary: db,
		})
		if calErr != nil {
			return calErr
		}
		chart, err = bazi.Cast(bazi.Input{
			Question:     *question,
			Gender:       *gender,
			CalendarType: *calendarType,
			BirthDate:    *birthDate,
			BirthTime:    *birthTime,
			IsLeapMonth:  *leapMonth,
		}, birth, cal)
	case "ziwei":
		loc, locErr := time.LoadLocation(opts.tz)
		if locErr != nil {
			return fmt.Errorf("加载时区 %q: %w", opts.tz, locErr)
		}
		birth, birthErr := ziwei.ParseBirth(ziwei.Input{
			Gender:          *gender,
			CalendarType:    *calendarType,
			BirthDate:       *birthDate,
			BirthTime:       *birthTime,
			IsLeapMonth:     *leapMonth,
			LeapMonthPolicy: *leapPolicy,
		}, ziwei.BirthOptions{
			Location:         loc,
			Longitude:        opts.lon,
			HasLongitude:     true,
			UseTrueSolarTime: opts.trueSolar,
		})
		if birthErr != nil {
			return birthErr
		}
		db, dbErr := calendar.ParseDayBoundary(opts.boundary)
		if dbErr != nil {
			return dbErr
		}
		// ParseBirth 已把晚子时的 SolarTime 归到次日 23 点；若再用子初边界
		// 构建历法，日柱会被二次推进一天，因此这里改用子正边界。
		if birth.LateZi && db == calendar.ZiChu {
			db = calendar.ZiZheng
		}
		cal, calErr := calendar.Build(calendar.Request{
			At:          birth.SolarTime,
			DayBoundary: db,
		})
		if calErr != nil {
			return calErr
		}
		chart, err = ziwei.Cast(ziwei.Input{
			Question:        *question,
			Gender:          *gender,
			CalendarType:    *calendarType,
			BirthDate:       *birthDate,
			BirthTime:       *birthTime,
			IsLeapMonth:     *leapMonth,
			LeapMonthPolicy: *leapPolicy,
		}, birth, cal)
	default:
		return fmt.Errorf("暂只支持 liuyao、daliuren、ziwei、xiaoliuren、meihua、qimen、bazi，收到 %q", *method)
	}
	if err != nil {
		return err
	}

	if *summary {
		switch p := chart.Payload.(type) {
		case liuyao.Payload:
			fmt.Println(p.Summary())
		case daliuren.Payload:
			fmt.Println(p.Summary())
		case ziwei.Payload:
			fmt.Println(p.Summary())
		case xiaoliuren.Payload:
			fmt.Println(p.Summary())
		case meihua.Payload:
			fmt.Println(p.Summary())
		case qimen.Payload:
			fmt.Println(p.Summary())
		case bazi.Payload:
			fmt.Println(p.Summary())
		}
		return nil
	}
	return encodeJSON(chart)
}

func castCLILiuYao(opts calendarOptions, question, lines, coins string) (schema.Chart, error) {
	in := liuyao.Input{Question: question}
	switch {
	case lines != "":
		in.Mode = liuyao.ModeManual
		for _, s := range splitList(lines) {
			k, err := liuyao.ParseLineKind(s)
			if err != nil {
				return schema.Chart{}, err
			}
			in.Lines = append(in.Lines, k)
		}
	case coins != "":
		in.Mode = liuyao.ModeCoin
		groups := splitList(coins)
		if len(groups) != 6 {
			return schema.Chart{}, fmt.Errorf("铜钱需 6 组，实为 %d", len(groups))
		}
		for i, g := range groups {
			if len([]rune(g)) != 3 {
				return schema.Chart{}, fmt.Errorf("第 %d 组铜钱需三位 0/1，实为 %q", i+1, g)
			}
			backs := 0
			for _, r := range []rune(g) {
				switch r {
				case '1':
					backs++
				case '0':
				default:
					return schema.Chart{}, fmt.Errorf("第 %d 组铜钱出现非法字符 %q", i+1, string(r))
				}
			}
			in.Backs[i] = backs
		}
	default:
		return schema.Chart{}, fmt.Errorf("请用 -lines 或 -coins 指定卦")
	}

	cal, err := opts.build()
	if err != nil {
		return schema.Chart{}, err
	}
	return liuyao.Cast(in, cal)
}

// splitList 按逗号或空白切分，兼容中文逗号与 PowerShell 的数组展开。
func splitList(s string) []string {
	s = strings.NewReplacer("，", ",", "、", ",").Replace(s)
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	})
}

func encodeJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// runMigrate 把旧 charts.json 并入 SQLite，给运维一个显式入口。
//
// serve 启动时也会自动做同样的事，这个子命令的价值在于：可以单独跑、能看到
// 详细统计、能在升级前先验证一次而不启动服务。
func runMigrate(args []string) error {
	fs := flag.NewFlagSet("migrate", flag.ContinueOnError)
	dataDir := fs.String("data", "", "数据目录，默认取 MINGYUN_DATA_DIR 或 ./data")
	from := fs.String("from", "", "旧盘面文件，默认 <data>/charts.json")
	db := fs.String("db", "", "SQLite 路径，默认 <data>/mingyun.db")
	dryRun := fs.Bool("dry-run", false, "只统计不写入")
	if err := fs.Parse(args); err != nil {
		return err
	}

	dir := strings.TrimSpace(*dataDir)
	if dir == "" {
		dir = strings.TrimSpace(os.Getenv("MINGYUN_DATA_DIR"))
	}
	if dir == "" {
		dir = "data"
	}
	sourcePath := *from
	if sourcePath == "" {
		sourcePath = filepath.Join(dir, "charts.json")
	}
	dbPath := *db
	if dbPath == "" {
		dbPath = filepath.Join(dir, "mingyun.db")
	}

	if _, err := os.Stat(sourcePath); err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("没有找到旧盘面文件 %s，无需迁移。\n", sourcePath)
			return nil
		}
		return fmt.Errorf("检查旧盘面文件 %s: %w", sourcePath, err)
	}

	if *dryRun {
		src, err := store.NewFile(sourcePath)
		if err != nil {
			return fmt.Errorf("读取旧盘面文件: %w", err)
		}
		_, total := src.List(store.ListOptions{})
		fmt.Printf("预演：%s 含 %d 张盘，将并入 %s（未写入任何内容）。\n", sourcePath, total, dbPath)
		return nil
	}

	sq, err := store.NewSQLite(dbPath)
	if err != nil {
		return fmt.Errorf("打开 SQLite %s: %w", dbPath, err)
	}
	defer func() { _ = sq.Close() }()

	before := sq.Len()
	stats, err := store.MigrateFromFile(sq, sourcePath)
	if err != nil {
		return err
	}
	fmt.Printf("迁移完成：旧文件 %d 张盘，导入 %d 张，已存在跳过 %d 张；库内记录 %d → %d。\n",
		stats.Total, stats.Imported, stats.Skipped, before, sq.Len())
	fmt.Printf("旧文件保持原样：%s\n", sourcePath)
	return nil
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", defaultAddr(), "监听地址，如 :8080")
	if err := fs.Parse(args); err != nil {
		return err
	}

	secret := []byte(os.Getenv("APP_SECRET"))
	if len(secret) < 16 {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			return fmt.Errorf("生成临时密钥: %w", err)
		}
		secret = buf
		fmt.Fprintln(os.Stderr, "警告：未设置 APP_SECRET（至少 16 字节），熵源复核使用临时密钥；模型 Key 仍使用数据目录本地密钥")
	}
	if len(secret) >= 16 && !ai.AppSecretUsable(string(secret)) {
		fmt.Fprintln(os.Stderr, "警告：APP_SECRET 仍是示例占位值，熵源签名可被伪造、模型 Key 加密改用数据目录本地密钥；请换成随机值")
	}
	es, err := entropy.NewSource(secret)
	if err != nil {
		return err
	}

	aiCfg := ai.LoadConfig()
	dataDir := strings.TrimSpace(os.Getenv("MINGYUN_DATA_DIR"))
	if dataDir == "" {
		dataDir = "data"
	}
	// 盘面存 SQLite：charts.json 每写一次就全量重拍快照，盘面多了会拖垮
	// 唯一的写锁。SQLite 只追加一行，且同样是单文件、零额外容器。
	// MINGYUN_STORE=file 可退回旧的文件存储，方便回滚与对照。
	charts, closeStore, storeDesc, err := openChartStore(dataDir)
	if err != nil {
		return err
	}
	defer closeStore()

	settings, err := ai.NewSettingsStoreWithSecret(filepath.Join(dataDir, "ai-settings.json"), aiCfg, []byte(os.Getenv("APP_SECRET")))
	if err != nil {
		fmt.Fprintf(os.Stderr, "警告：模型配置无法载入，网页设置转为只读，运行时回落到环境变量：%v\n", err)
		settings = ai.NewDegradedSettings(aiCfg, fmt.Sprintf("%v。请恢复加密时使用的 APP_SECRET 或 ai-settings.key，或删除该文件后重启；修复前网页只能查看。", err))
	}
	aiCfg = settings.Config()
	if aiCfg.Enabled() {
		fmt.Printf("AI 解读已启用: provider=%s model=%s source=%s\n", aiCfg.Provider(), aiCfg.Model, settings.View().Source)
	} else {
		fmt.Printf("AI 解读未配置：使用离线盘面摘要；可在网页「模型」页接入，或设置 MINGYUN_AI_* 环境变量\n")
	}
	if fb := settings.FallbackConfig(); fb.Enabled() {
		fmt.Printf("备用线路已启用: provider=%s model=%s source=%s\n", fb.Provider(), fb.Model, settings.View().Fallback.Source)
	}
	fmt.Printf("数据目录: %s（盘面 %s，模型 ai-settings.json）\n", dataDir, storeDesc)

	// PC 端走 Nginx 同源，默认不开 CORS；只有显式配了来源（移动端直连、
	// 本地调试）才加白名单，不配时中间件直接透传，行为与以前一致。
	origins := splitList(os.Getenv("MINGYUN_CORS_ORIGINS"))
	handler := httpapi.NewWithSettings(version, charts, es, settings)
	if len(origins) > 0 {
		handler = httpapi.WithCORS(handler, origins)
		fmt.Printf("跨源白名单: %s\n", strings.Join(origins, ", "))
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		fmt.Printf("mingyun %s 正在监听 %s\n", version, *addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		fmt.Println("收到退出信号，正在关闭…")
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func defaultAddr() string {
	if port := os.Getenv("APP_PORT"); port != "" {
		return ":" + port
	}
	return ":8080"
}

// openChartStore 按 MINGYUN_STORE 选择盘面存储。
//
//   - sqlite（默认）：data/mingyun.db；首次启动时把 data/charts.json 里的旧盘面
//     幂等导入，旧文件原样保留，不做删除也不做改名校验。
//   - file：退回旧的文件存储，用于回滚或对照。
//
// 打开 SQLite 失败时退到文件存储、再退到内存，保持既有「服务总能起来」的
// 行为——PC 端不会因为存储层故障打不开。
func openChartStore(dataDir string) (store.ChartStore, func(), string, error) {
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("MINGYUN_STORE")))
	legacyPath := filepath.Join(dataDir, "charts.json")

	if mode != "file" {
		dbPath := filepath.Join(dataDir, "mingyun.db")
		sq, err := store.NewSQLite(dbPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "警告：SQLite 盘面库无法打开，退回文件存储：%v\n", err)
		} else {
			if stats, mErr := store.MigrateFromFile(sq, legacyPath); mErr != nil {
				fmt.Fprintf(os.Stderr, "警告：旧盘面文件导入失败，已跳过（原文件保留）：%v\n", mErr)
			} else if stats.Total > 0 {
				fmt.Printf("旧盘面已并入 SQLite：导入 %d 条，已存在跳过 %d 条（共 %d 条）\n",
					stats.Imported, stats.Skipped, stats.Total)
			}
			desc := "mingyun.db"
			if n := sq.Len(); n > 0 {
				desc = fmt.Sprintf("%s，%d 张盘", desc, n)
			}
			return sq, func() { _ = sq.Close() }, desc, nil
		}
	}

	if st, err := store.NewFile(legacyPath); err == nil {
		return st, func() {}, "charts.json", nil
	} else {
		fmt.Fprintf(os.Stderr, "警告：盘面文件无法载入，本次退化为内存存储：%v\n", err)
	}
	return store.NewMemory(), func() {}, "内存（重启即丢）", nil
}
