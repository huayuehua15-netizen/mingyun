package store

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
)

// Reading 一条解读缓存。
//
// 缓存的是「同一张盘 + 同一个问题 + 同一个提示词版本 + 同一个模型」下的
// 完整正文：命中后按原 SSE 协议回放，不再调用模型，也不消耗额度。
// 盘面事实由引擎保证，提示词与模型都进了缓存键，所以回放不会给出与
// 当前配置不符的内容。
type Reading struct {
	// CacheKey 见 ReadingCacheKey。
	CacheKey string
	ChartID  string
	Method   string
	// SnapshotHash 命中时用于排查：确认回放的是同一副卦。
	SnapshotHash string
	Question     string
	Style        string
	// PromptVersion 提示词版本，改动提示词后旧缓存自然失效。
	PromptVersion string
	Content       string
	Mode          string
	Model         string
	Provider      string
	PromptTokens  int
	OutputTokens  int
	// Hits 命中次数，只用于观察缓存收益。
	Hits      int
	CreatedAt time.Time
}

// ReadingCache 解读缓存接口。
//
// 与 MessageStore 一样是可选的：只有 SQLite 实现它。文件与内存存储没有
// 实现，调用方用类型断言探测，取不到就每次都走模型，行为与接入前一致。
type ReadingCache interface {
	// GetReading 取一条缓存，未命中返回 false。
	GetReading(key string) (Reading, bool)
	// SaveReading 写入缓存。同一个键重复写入时覆盖正文并重置命中计数。
	SaveReading(Reading) error
	// BumpReadingHit 命中计数加一，失败只影响统计。
	BumpReadingHit(key string) error
}

// UsageStore 按天用量接口，同样只有 SQLite 实现。
//
// 单体部署下按天累加用一张表就够：真正需要 Redis 原子计数的是多副本，
// 那要等 api 横向扩容时再说。
type UsageStore interface {
	// AddUsage 给 (day, subject, kind) 加 delta 并返回累计值。
	// delta 为负表示退还额度（生成失败时回滚），结果不会小于 0。
	AddUsage(day, subject, kind string, delta int) (int, error)
	// Usage 返回某天某个主体的全部用量，键是 kind。
	Usage(day, subject string) (map[string]int, error)
}

// 用量类型。
const (
	// UsageInterpret 首轮解读。
	UsageInterpret = "interpret"
	// UsageFollowup 盘内追问。
	UsageFollowup = "followup"
)

// ReadingCacheKey 计算解读缓存键。
//
// 组成：盘面内容指纹 + 归一化后的问题 + 文风 + 提示词版本 + 模型名。
// 任何一项变化都应当重新生成：换模型后旧文风会不一致，改提示词后
// 旧的判读口径也可能过时。answer 与 question 都做去空白归一化，
// 避免用户多打一个空格就浪费一次模型调用。
func ReadingCacheKey(snapshotHash, question, style, promptVersion, model string) string {
	if snapshotHash == "" {
		return ""
	}
	var b strings.Builder
	b.WriteString(snapshotHash)
	b.WriteByte('\n')
	b.WriteString(normalizeCacheText(question))
	b.WriteByte('\n')
	b.WriteString(style)
	b.WriteByte('\n')
	b.WriteString(promptVersion)
	b.WriteByte('\n')
	b.WriteString(model)
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

// normalizeCacheText 收掉首尾空白并把连续空白压成一个空格。
func normalizeCacheText(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
