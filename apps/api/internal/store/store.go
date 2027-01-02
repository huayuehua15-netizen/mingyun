// Package store 保存排盘结果。
//
// 现在只有内存实现：进程重启即丢，够 M1/M2 前半段联调用。Postgres 实现在
// M2 接入时替换本包的 ChartStore 即可，HTTP 层不需要改。
package store

import (
	"fmt"
	"sync"
	"time"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/entropy"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

// Record 一条盘面记录。
type Record struct {
	ChartID   string        `json:"chart_id"`
	Method    schema.Method `json:"method"`
	Question  string        `json:"question,omitempty"`
	Summary   string        `json:"summary,omitempty"`
	Chart     schema.Chart  `json:"chart"`
	CreatedAt time.Time     `json:"created_at"`
	Entropy   *entropy.Toss `json:"entropy,omitempty"`
	// SnapshotHash 是盘面内容指纹，见 SnapshotHash。写入时留空则由存储侧补算，
	// 这样内存与文件后端不需要改也能带上这个字段。
	SnapshotHash string `json:"snapshot_hash,omitempty"`
	// 验案闭环：本人复盘（应/半应/不应/未应）、复盘笔记与解读批注。
	// 这些不是模型产物，只随 PATCH /charts/{id}/review 更新。
	Outcome     string    `json:"outcome,omitempty"`
	OutcomeNote string    `json:"outcome_note,omitempty"`
	OutcomeAt   time.Time `json:"outcome_at,omitempty"`
	Notes       string    `json:"notes,omitempty"`
	NotesAt     time.Time `json:"notes_at,omitempty"`
}

// Review 一张盘的验案复盘字段。空字符串表示清空该项。
type Review struct {
	Outcome     string
	OutcomeNote string
	OutcomeAt   time.Time
	Notes       string
	NotesAt     time.Time
}

// ReviewStore 验案复盘的存储能力。SQLite 与内存实现支持；文件后端不支持，
// 调用方用类型断言探测，取不到时按「该后端不支持复盘字段」处理。
type ReviewStore interface {
	// SaveReview 覆盖一张盘的复盘字段。盘面不存在时 found 为 false。
	SaveReview(chartID string, review Review) (rec Record, found bool, err error)
}

// ListOptions 列表查询参数。
type ListOptions struct {
	Method string
	Limit  int
	Offset int
}

// ChartStore 盘面存储接口。
type ChartStore interface {
	Save(Record) error
	Get(id string) (Record, bool)
	List(ListOptions) ([]Record, int)
}

// Memory 内存实现，并发安全。
type Memory struct {
	mu    sync.RWMutex
	byID  map[string]Record
	order []string // 创建顺序，自旧到新
}

// NewMemory 构造内存存储。
func NewMemory() *Memory {
	return &Memory{byID: make(map[string]Record)}
}

// Save 写入一条记录。ID 重复时报错，避免覆盖。
func (m *Memory) Save(rec Record) error {
	if rec.ChartID == "" {
		return fmt.Errorf("chart_id 不能为空")
	}
	if rec.SnapshotHash == "" {
		rec.SnapshotHash = SnapshotHash(rec.Chart)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.byID[rec.ChartID]; exists {
		return fmt.Errorf("盘面 %s 已存在", rec.ChartID)
	}
	m.byID[rec.ChartID] = rec
	m.order = append(m.order, rec.ChartID)
	return nil
}

// Get 按 ID 取记录。
func (m *Memory) Get(id string) (Record, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.byID[id]
	return rec, ok
}

// SaveReview 覆盖一条记录的复盘字段，语义与 SQLite.SaveReview 一致。
func (m *Memory) SaveReview(chartID string, review Review) (Record, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.byID[chartID]
	if !ok {
		return Record{}, false, nil
	}
	rec.Outcome = review.Outcome
	rec.OutcomeNote = review.OutcomeNote
	rec.OutcomeAt = review.OutcomeAt
	rec.Notes = review.Notes
	rec.NotesAt = review.NotesAt
	m.byID[chartID] = rec
	return rec, true, nil
}

// List 按创建时间倒序返回记录，并给出过滤后的总数。
func (m *Memory) List(opts ListOptions) ([]Record, int) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]Record, 0, opts.Limit)
	total, skipped := 0, 0
	for i := len(m.order) - 1; i >= 0; i-- {
		rec := m.byID[m.order[i]]
		if opts.Method != "" && string(rec.Method) != opts.Method {
			continue
		}
		total++
		if skipped < opts.Offset {
			skipped++
			continue
		}
		if opts.Limit > 0 && len(out) >= opts.Limit {
			continue
		}
		out = append(out, rec)
	}
	return out, total
}

// Len 返回记录数，供健康检查与测试使用。
func (m *Memory) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.byID)
}

// snapshot 按创建顺序返回一份记录切片，供文件存储落盘。
func (m *Memory) snapshot() []Record {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Record, 0, len(m.order))
	for _, id := range m.order {
		out = append(out, m.byID[id])
	}
	return out
}

// remove 在落盘失败时回滚刚写入的记录。
func (m *Memory) remove(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.byID[id]; !ok {
		return
	}
	delete(m.byID, id)
	for i, v := range m.order {
		if v == id {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
}
