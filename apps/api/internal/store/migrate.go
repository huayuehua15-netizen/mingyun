package store

import (
	"fmt"
	"log"
)

// MigrateStats 一次迁移的统计结果。
type MigrateStats struct {
	Imported int
	Skipped  int
	Total    int
}

// MigrateFromFile 把旧 charts.json 里的盘面并入 SQLite。
//
// 幂等：以 chart_id 为主键，已存在的记录跳过，不会重复写入也不会覆盖。
// 迁移失败不阻塞启动——旧文件原样保留，下次启动还会再试一次。
func MigrateFromFile(s *SQLite, path string) (MigrateStats, error) {
	var stats MigrateStats
	if s == nil || path == "" {
		return stats, nil
	}

	source, err := NewFile(path)
	if err != nil {
		return stats, fmt.Errorf("读取旧盘面文件 %s: %w", path, err)
	}
	records, total := source.List(ListOptions{})
	stats.Total = total
	if total == 0 {
		return stats, nil
	}

	for _, rec := range records {
		if _, exists := s.Get(rec.ChartID); exists {
			stats.Skipped++
			continue
		}
		if err := s.Save(rec); err != nil {
			log.Printf("迁移盘面 %s 失败: %v", rec.ChartID, err)
			stats.Skipped++
			continue
		}
		stats.Imported++
	}
	return stats, nil
}
