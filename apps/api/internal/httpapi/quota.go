package httpapi

import (
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/store"
)

// 这一组文件负责「解读缓存」与「按天额度」两件可选的运营能力。
//
// 两者都只在 SQLite 后端可用：文件与内存后端没有对应表，探测不到就整段
// 跳过，行为与本轮改动之前完全一致。这样 PC 端无论用哪种存储都不受影响。

// readingCache 返回解读缓存，不可用时为 nil。
func (s *Server) readingCache() store.ReadingCache {
	cache, ok := s.store.(store.ReadingCache)
	if !ok {
		return nil
	}
	return cache
}

// usageStore 返回用量存储，不可用时为 nil。
func (s *Server) usageStore() store.UsageStore {
	usage, ok := s.store.(store.UsageStore)
	if !ok {
		return nil
	}
	return usage
}

// quotaPolicy 每日额度策略。
//
// 默认不限额：自部署用户装完就能用，不会因为忘记配额度而被挡在门外。
// 想限额就设 MINGYUN_DAILY_INTERPRET / MINGYUN_DAILY_FOLLOWUP，值为正整数，
// 0 或留空表示不限。
type quotaPolicy struct {
	interpret int
	followup  int
}

// quotaFromEnv 读环境变量。非法值忽略并保持不限额，避免配置写错导致全站不可用。
func quotaFromEnv() quotaPolicy {
	return quotaPolicy{
		interpret: positiveEnvInt("MINGYUN_DAILY_INTERPRET"),
		followup:  positiveEnvInt("MINGYUN_DAILY_FOLLOWUP"),
	}
}

func positiveEnvInt(key string) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// limitFor 返回某类用量的上限，0 表示不限。
func (p quotaPolicy) limitFor(kind string) int {
	switch kind {
	case store.UsageInterpret:
		return p.interpret
	case store.UsageFollowup:
		return p.followup
	default:
		return 0
	}
}

// quotaDay 返回「今天」的日期键，按服务器本地时区。
//
// 用本地日期而不是 UTC：额度是给人看的，用户在东八区晚上十一点用掉的次数
// 应该算在当天，而不是被 UTC 提前切到第二天。
func quotaDay(now time.Time) string {
	return now.In(time.Local).Format("2006-01-02")
}

// usageSubject 标识额度归属。
//
// 目前没有账号体系，按「登录令牌优先、其次客户端 IP」来区分：
// 同一个 NAT 后的多个设备会共享额度，这是没有账号时的固有限制。
// 等接入账号后只需换掉这个函数。
func usageSubject(r *http.Request) string {
	if token := strings.TrimSpace(r.Header.Get("Authorization")); token != "" {
		return "tok:" + token
	}
	if id := strings.TrimSpace(r.Header.Get("X-Device-Id")); id != "" {
		return "dev:" + id
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if host == "" {
		host = "unknown"
	}
	return "ip:" + host
}

// consumeQuota 先占用一次额度。
//
// 返回 (remaining, ok)：ok 为 false 表示超额。超额时不写库，
// 调用方直接回 10201，不会产生任何模型调用。
func (s *Server) consumeQuota(r *http.Request, kind string, limit int) (int, bool) {
	if limit <= 0 {
		return 0, true
	}
	usage := s.usageStore()
	if usage == nil {
		return 0, true
	}
	n, err := usage.AddUsage(quotaDay(s.now()), usageSubject(r), kind, 1)
	if err != nil {
		// 计数失败不应该拦住用户：宁可放行也不要把解读卡死。
		log.Printf("累加用量失败: %v", err)
		return 0, true
	}
	if n > limit {
		// 已经写进去的那一次要退回来，避免用户重试时被连续多扣。
		if _, rErr := usage.AddUsage(quotaDay(s.now()), usageSubject(r), kind, -1); rErr != nil {
			log.Printf("回滚用量失败: %v", rErr)
		}
		return 0, false
	}
	return limit - n, true
}

// releaseQuota 生成失败时退还一次额度。
func (s *Server) releaseQuota(r *http.Request, kind string, limit int) {
	if limit <= 0 {
		return
	}
	usage := s.usageStore()
	if usage == nil {
		return
	}
	if _, err := usage.AddUsage(quotaDay(s.now()), usageSubject(r), kind, -1); err != nil {
		log.Printf("退还用量失败: %v", err)
	}
}
