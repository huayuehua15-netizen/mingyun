package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// 解读缓存与按天用量都放在 SQLite 里，和盘面、消息共用一份文件。
//
// 之所以不单独抽一个 Redis：单体部署下这两张表的数据量都远小于盘面表，
// 每天几千次的读写用同一个连接串行处理完全够用，还能少一个要运维的组件。

// GetReading 取一条缓存。未命中返回 false，让调用方照常走模型。
func (s *SQLite) GetReading(key string) (Reading, bool) {
	if key == "" {
		return Reading{}, false
	}
	row := s.db.QueryRowContext(context.Background(),
		`SELECT cache_key, chart_id, method, snapshot_hash, question, style, prompt_version,
		        content, mode, model, provider, prompt_tokens, output_tokens, hits, created_at
		   FROM readings WHERE cache_key = ?`, key)

	var (
		r         Reading
		createdAt string
	)
	if err := row.Scan(&r.CacheKey, &r.ChartID, &r.Method, &r.SnapshotHash, &r.Question, &r.Style,
		&r.PromptVersion, &r.Content, &r.Mode, &r.Model, &r.Provider,
		&r.PromptTokens, &r.OutputTokens, &r.Hits, &createdAt); err != nil {
		return Reading{}, false
	}
	if at, pErr := time.Parse(time.RFC3339Nano, createdAt); pErr == nil {
		r.CreatedAt = at
	}
	return r, true
}

// SaveReading 写入或覆盖一条缓存。
//
// 同一个键再写一次表示「上一条是旧提示词/旧模型下的产物」，直接覆盖正文
// 并清空命中计数，避免回放已经过时的口径。
func (s *SQLite) SaveReading(r Reading) error {
	if r.CacheKey == "" {
		return fmt.Errorf("缓存键不能为空")
	}
	if r.Content == "" {
		return fmt.Errorf("缓存正文不能为空")
	}
	createdAt := r.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	_, err := s.db.ExecContext(context.Background(),
		`INSERT INTO readings (cache_key, chart_id, method, snapshot_hash, question, style, prompt_version,
		                       content, mode, model, provider, prompt_tokens, output_tokens, hits, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?)
		 ON CONFLICT(cache_key) DO UPDATE SET
		   content = excluded.content,
		   mode = excluded.mode,
		   model = excluded.model,
		   provider = excluded.provider,
		   prompt_tokens = excluded.prompt_tokens,
		   output_tokens = excluded.output_tokens,
		   hits = 0,
		   created_at = excluded.created_at`,
		r.CacheKey, r.ChartID, r.Method, r.SnapshotHash, r.Question, r.Style, r.PromptVersion,
		r.Content, r.Mode, r.Model, r.Provider, r.PromptTokens, r.OutputTokens,
		createdAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("写入解读缓存 %s: %w", r.CacheKey, err)
	}
	return nil
}

// BumpReadingHit 命中次数加一。失败只影响统计，调用方不必处理。
func (s *SQLite) BumpReadingHit(key string) error {
	if key == "" {
		return nil
	}
	_, err := s.db.ExecContext(context.Background(),
		`UPDATE readings SET hits = hits + 1 WHERE cache_key = ?`, key)
	return err
}

// AddUsage 给 (day, subject, kind) 加 delta 并返回累计值。
//
// 用 ON CONFLICT 的原子自增，避免「先查再写」两条语句之间的竞态。
// kind 区分解读与追问，方便分别设限。delta 为负时用于失败回滚，
// 用 MAX(0, ...) 兜底，避免连点重试把计数压成负数。
func (s *SQLite) AddUsage(day, subject, kind string, delta int) (int, error) {
	if day == "" || subject == "" || kind == "" {
		return 0, fmt.Errorf("用量记录缺少 day / subject / kind")
	}
	if delta == 0 {
		var n int
		err := s.db.QueryRowContext(context.Background(),
			`SELECT n FROM usage_daily WHERE day = ? AND subject = ? AND kind = ?`,
			day, subject, kind).Scan(&n)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		if err != nil {
			return 0, fmt.Errorf("读取用量 %s/%s/%s: %w", day, subject, kind, err)
		}
		return n, nil
	}

	var n int
	err := s.db.QueryRowContext(context.Background(),
		`INSERT INTO usage_daily (day, subject, kind, n) VALUES (?, ?, ?, MAX(0, ?))
		 ON CONFLICT(day, subject, kind) DO UPDATE SET n = MAX(0, n + ?)
		 RETURNING n`,
		day, subject, kind, delta, delta,
	).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("累加用量 %s/%s/%s: %w", day, subject, kind, err)
	}
	return n, nil
}

// Usage 返回某天某个主体的全部用量，键是 kind。没有记录时返回空 map。
func (s *SQLite) Usage(day, subject string) (map[string]int, error) {
	if day == "" || subject == "" {
		return map[string]int{}, nil
	}
	rows, err := s.db.QueryContext(context.Background(),
		`SELECT kind, n FROM usage_daily WHERE day = ? AND subject = ?`, day, subject)
	if err != nil {
		return nil, fmt.Errorf("读取用量 %s/%s: %w", day, subject, err)
	}
	defer func() { _ = rows.Close() }()

	out := make(map[string]int, 4)
	for rows.Next() {
		var (
			kind string
			n    int
		)
		if err := rows.Scan(&kind, &n); err != nil {
			return nil, fmt.Errorf("解析用量 %s/%s: %w", day, subject, err)
		}
		out[kind] = n
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取用量 %s/%s: %w", day, subject, err)
	}
	return out, nil
}

// 编译期确认 SQLite 满足三个可选接口，避免改动方法签名后调用方静默降级。
var (
	_ ReadingCache = (*SQLite)(nil)
	_ UsageStore   = (*SQLite)(nil)
	_ MessageStore = (*SQLite)(nil)
)
