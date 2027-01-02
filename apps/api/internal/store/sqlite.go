package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite" // 纯 Go 实现，CGO_ENABLED=0 也能编译

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/entropy"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

// schemaSQL 是最小可用表结构。
//
// chart_json 整块存 schema.Chart 的 JSON，暂不拆列：当前没有任何查询需要
// 打到盘面内部（handleGetChart 整块取，handleListCharts 只用摘要字段）。
// 以后要按格局标签或六亲筛选，再补 json_extract() 虚拟列与索引即可。
const schemaSQL = `
CREATE TABLE IF NOT EXISTS charts (
	seq          INTEGER PRIMARY KEY AUTOINCREMENT,
	chart_id     TEXT NOT NULL UNIQUE,
	method       TEXT NOT NULL,
	question     TEXT NOT NULL DEFAULT '',
	summary      TEXT NOT NULL DEFAULT '',
	chart_json   TEXT NOT NULL,
	entropy_json TEXT,
	created_at   TEXT NOT NULL,
	outcome      TEXT NOT NULL DEFAULT '',
	outcome_note TEXT NOT NULL DEFAULT '',
	outcome_at   TEXT NOT NULL DEFAULT '',
	notes        TEXT NOT NULL DEFAULT '',
	notes_at     TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_charts_method_seq ON charts(method, seq DESC);
CREATE TABLE IF NOT EXISTS messages (
	seq           INTEGER PRIMARY KEY AUTOINCREMENT,
	message_id    TEXT NOT NULL UNIQUE,
	chart_id      TEXT NOT NULL,
	msg_seq       INTEGER NOT NULL,
	role          TEXT NOT NULL,
	kind          TEXT NOT NULL,
	content       TEXT NOT NULL,
	mode          TEXT NOT NULL DEFAULT '',
	model         TEXT NOT NULL DEFAULT '',
	provider      TEXT NOT NULL DEFAULT '',
	prompt_tokens INTEGER NOT NULL DEFAULT 0,
	output_tokens INTEGER NOT NULL DEFAULT 0,
	created_at    TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_messages_chart ON messages(chart_id, msg_seq);
CREATE TABLE IF NOT EXISTS readings (
	cache_key      TEXT PRIMARY KEY,
	chart_id       TEXT NOT NULL,
	method         TEXT NOT NULL DEFAULT '',
	snapshot_hash  TEXT NOT NULL DEFAULT '',
	question       TEXT NOT NULL DEFAULT '',
	style          TEXT NOT NULL DEFAULT '',
	prompt_version TEXT NOT NULL DEFAULT '',
	content        TEXT NOT NULL,
	mode           TEXT NOT NULL DEFAULT '',
	model          TEXT NOT NULL DEFAULT '',
	provider       TEXT NOT NULL DEFAULT '',
	prompt_tokens  INTEGER NOT NULL DEFAULT 0,
	output_tokens  INTEGER NOT NULL DEFAULT 0,
	hits           INTEGER NOT NULL DEFAULT 0,
	created_at     TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_readings_chart ON readings(chart_id);
CREATE TABLE IF NOT EXISTS usage_daily (
	day     TEXT NOT NULL,
	subject TEXT NOT NULL,
	kind    TEXT NOT NULL,
	n       INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (day, subject, kind)
);
`

// charts 表的历史列补丁。用 CREATE TABLE IF NOT EXISTS 建的表在老库里已经
// 存在，新增列只能靠 ALTER TABLE，而 SQLite 不支持 ADD COLUMN IF NOT EXISTS，
// 所以逐条执行并忽略「列已存在」这一类错误。
var chartColumnMigrations = []string{
	`ALTER TABLE charts ADD COLUMN snapshot_hash TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE charts ADD COLUMN outcome TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE charts ADD COLUMN outcome_note TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE charts ADD COLUMN outcome_at TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE charts ADD COLUMN notes TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE charts ADD COLUMN notes_at TEXT NOT NULL DEFAULT ''`,
}

var chartIndexMigrations = []string{
	`CREATE INDEX IF NOT EXISTS idx_charts_hash ON charts(snapshot_hash)`,
}

// SQLite 盘面存储。
//
// 替代 File 的整文件快照：每次 Save 只追加一行，写入量 O(1) 而不是 O(数据集)。
// 连接池固定 1 条连接，让所有写与读在 Go 侧串行，从根上避免 SQLITE_BUSY，
// 也不需要 `_txlock=immediate` 之类的调参。单实例部署下这不是瓶颈——一次
// 排盘只写一行，一次读取只取一行，真正的长耗时都在 LLM 那边，不占连接。
type SQLite struct {
	db *sql.DB
}

// NewSQLite 打开或创建一份 SQLite 存储，并建好表与索引。
func NewSQLite(path string) (*SQLite, error) {
	if path == "" {
		return nil, fmt.Errorf("SQLite 路径不能为空")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("创建数据目录 %s: %w", dir, err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return nil, fmt.Errorf("收紧数据目录 %s: %w", dir, err)
	}

	// filepath.ToSlash：Windows 的反斜杠在 SQLite 的 URI 里会被当成转义符。
	// WAL：读写互不阻塞；busy_timeout：偶发争用时等待而不是立刻报错。
	dsn := "file:" + filepath.ToSlash(path) +
		"?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)" +
		"&_pragma=synchronous(NORMAL)" +
		"&_pragma=foreign_keys(1)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开 SQLite %s: %w", path, err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("连接 SQLite %s: %w", path, err)
	}
	if _, err := db.ExecContext(context.Background(), schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("初始化 SQLite 表结构 %s: %w", path, err)
	}
	for _, stmt := range chartColumnMigrations {
		// duplicate column name：老版本建的表已经有这一列，属于正常情况。
		if _, err := db.ExecContext(context.Background(), stmt); err != nil &&
			!strings.Contains(err.Error(), "duplicate column name") {
			_ = db.Close()
			return nil, fmt.Errorf("升级 SQLite 表结构 %s: %w", path, err)
		}
	}
	for _, stmt := range chartIndexMigrations {
		if _, err := db.ExecContext(context.Background(), stmt); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("建立索引 %s: %w", path, err)
		}
	}
	return &SQLite{db: db}, nil
}

// Save 写入一条记录。chart_id 重复时报错，语义与 Memory / File 一致。
func (s *SQLite) Save(rec Record) error {
	if rec.ChartID == "" {
		return fmt.Errorf("chart_id 不能为空")
	}
	if rec.SnapshotHash == "" {
		rec.SnapshotHash = SnapshotHash(rec.Chart)
	}
	createdAt := rec.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	chartJSON, err := json.Marshal(rec.Chart)
	if err != nil {
		return fmt.Errorf("序列化盘面 %s: %w", rec.ChartID, err)
	}
	var entropyJSON any
	if rec.Entropy != nil {
		raw, mErr := json.Marshal(rec.Entropy)
		if mErr != nil {
			return fmt.Errorf("序列化熵源 %s: %w", rec.ChartID, mErr)
		}
		entropyJSON = string(raw)
	}

	ctx := context.Background()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("打开事务: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	switch qErr := tx.QueryRowContext(ctx, `SELECT 1 FROM charts WHERE chart_id = ?`, rec.ChartID).Scan(&exists); {
	case qErr == nil:
		return fmt.Errorf("盘面 %s 已存在", rec.ChartID)
	case !errors.Is(qErr, sql.ErrNoRows):
		return fmt.Errorf("检查盘面 %s 是否重复: %w", rec.ChartID, qErr)
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO charts (chart_id, method, question, summary, chart_json, entropy_json, created_at, snapshot_hash,
			outcome, outcome_note, outcome_at, notes, notes_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.ChartID,
		string(rec.Method),
		rec.Question,
		rec.Summary,
		string(chartJSON),
		entropyJSON,
		createdAt.UTC().Format(time.RFC3339Nano),
		rec.SnapshotHash,
		rec.Outcome,
		rec.OutcomeNote,
		formatReviewTime(rec.OutcomeAt),
		rec.Notes,
		formatReviewTime(rec.NotesAt),
	); err != nil {
		return fmt.Errorf("写入盘面 %s: %w", rec.ChartID, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交盘面 %s: %w", rec.ChartID, err)
	}
	return nil
}

const selectColumns = `chart_id, method, question, summary, chart_json, entropy_json, created_at, snapshot_hash,
	outcome, outcome_note, outcome_at, notes, notes_at`

// Get 按 ID 取记录。
func (s *SQLite) Get(id string) (Record, bool) {
	if id == "" {
		return Record{}, false
	}
	row := s.db.QueryRowContext(context.Background(),
		`SELECT `+selectColumns+` FROM charts WHERE chart_id = ?`, id)
	rec, err := scanRecord(row)
	if err != nil {
		return Record{}, false
	}
	return rec, true
}

// List 按写入顺序倒序返回记录，并给出过滤后的总数。
//
// 用 seq DESC 而不是 created_at DESC：与 Memory「按创建顺序倒序」完全等价，
// 也不会因为调用方给的 created_at 不单调而打乱顺序。
func (s *SQLite) List(opts ListOptions) ([]Record, int) {
	ctx := context.Background()

	where := ""
	var args []any
	if opts.Method != "" {
		where = " WHERE method = ?"
		args = append(args, opts.Method)
	}

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM charts`+where, args...).Scan(&total); err != nil {
		return []Record{}, 0
	}

	query := `SELECT ` + selectColumns + ` FROM charts` + where + ` ORDER BY seq DESC`
	if opts.Limit > 0 {
		query += ` LIMIT ?`
		args = append(args, opts.Limit)
		if opts.Offset > 0 {
			query += ` OFFSET ?`
			args = append(args, opts.Offset)
		}
	} else if opts.Offset > 0 {
		query += ` LIMIT -1 OFFSET ?`
		args = append(args, opts.Offset)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return []Record{}, total
	}
	defer func() { _ = rows.Close() }()

	out := make([]Record, 0, 16)
	for rows.Next() {
		rec, scanErr := scanRecord(rows)
		if scanErr != nil {
			continue
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return []Record{}, total
	}
	return out, total
}

// Len 返回记录数，供健康检查与测试使用。
func (s *SQLite) Len() int {
	var n int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM charts`).Scan(&n); err != nil {
		return 0
	}
	return n
}

// Close 关闭数据库连接，供 serve 退出时调用。
func (s *SQLite) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// SaveMessage 追加一条消息，并按 chart_id 分配递增的 Seq。
//
// 同一 message_id 重复写入视为幂等：重放同一请求不会在历史里留下两条。
func (s *SQLite) SaveMessage(msg Message) (Message, error) {
	ctx := context.Background()
	if msg.ChartID == "" {
		return Message{}, fmt.Errorf("chart_id 不能为空")
	}
	if msg.MessageID == "" {
		msg.MessageID = newMessageID()
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now()
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Message{}, fmt.Errorf("打开事务: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var existing int
	switch qErr := tx.QueryRowContext(ctx,
		`SELECT msg_seq FROM messages WHERE message_id = ?`, msg.MessageID).Scan(&existing); {
	case qErr == nil:
		msg.Seq = existing
		return msg, nil
	case !errors.Is(qErr, sql.ErrNoRows):
		return Message{}, fmt.Errorf("检查消息 %s 是否重复: %w", msg.MessageID, qErr)
	}

	var next int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(msg_seq), 0) + 1 FROM messages WHERE chart_id = ?`, msg.ChartID).Scan(&next); err != nil {
		return Message{}, fmt.Errorf("分配消息序号 %s: %w", msg.ChartID, err)
	}
	msg.Seq = next

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO messages (message_id, chart_id, msg_seq, role, kind, content, mode, model, provider, prompt_tokens, output_tokens, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		msg.MessageID,
		msg.ChartID,
		msg.Seq,
		msg.Role,
		msg.Kind,
		msg.Content,
		msg.Mode,
		msg.Model,
		msg.Provider,
		msg.PromptTokens,
		msg.OutputTokens,
		msg.CreatedAt.UTC().Format(time.RFC3339Nano),
	); err != nil {
		return Message{}, fmt.Errorf("写入消息 %s: %w", msg.MessageID, err)
	}
	if err := tx.Commit(); err != nil {
		return Message{}, fmt.Errorf("提交消息 %s: %w", msg.MessageID, err)
	}
	return msg, nil
}

// ListMessages 按 msg_seq 升序返回一张盘的全部消息。
func (s *SQLite) ListMessages(chartID string) ([]Message, error) {
	if chartID == "" {
		return []Message{}, nil
	}
	rows, err := s.db.QueryContext(context.Background(),
		`SELECT message_id, chart_id, msg_seq, role, kind, content, mode, model, provider,
		        prompt_tokens, output_tokens, created_at
		   FROM messages WHERE chart_id = ? ORDER BY msg_seq ASC`, chartID)
	if err != nil {
		return nil, fmt.Errorf("读取消息 %s: %w", chartID, err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]Message, 0, 16)
	for rows.Next() {
		var (
			msg       Message
			createdAt string
		)
		if err := rows.Scan(&msg.MessageID, &msg.ChartID, &msg.Seq, &msg.Role, &msg.Kind, &msg.Content,
			&msg.Mode, &msg.Model, &msg.Provider, &msg.PromptTokens, &msg.OutputTokens, &createdAt); err != nil {
			return nil, fmt.Errorf("解析消息 %s: %w", chartID, err)
		}
		if at, pErr := time.Parse(time.RFC3339Nano, createdAt); pErr == nil {
			msg.CreatedAt = at
		}
		out = append(out, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取消息 %s: %w", chartID, err)
	}
	return out, nil
}

// rowScanner 让 QueryRow 与 Rows 共用同一段解码逻辑。
type rowScanner interface {
	Scan(dest ...any) error
}

func scanRecord(row rowScanner) (Record, error) {
	var (
		rec         Record
		method      string
		chartJSON   string
		entropyJSON sql.NullString
		createdAt   string
		outcomeAt   string
		notesAt     string
	)
	if err := row.Scan(
		&rec.ChartID, &method, &rec.Question, &rec.Summary,
		&chartJSON, &entropyJSON, &createdAt, &rec.SnapshotHash,
		&rec.Outcome, &rec.OutcomeNote, &outcomeAt, &rec.Notes, &notesAt,
	); err != nil {
		return Record{}, err
	}
	rec.Method = schema.Method(method)

	if err := json.Unmarshal([]byte(chartJSON), &rec.Chart); err != nil {
		return Record{}, fmt.Errorf("解析盘面 %s: %w", rec.ChartID, err)
	}
	if rec.SnapshotHash == "" {
		// 老库没有这一列，或写入时没算：按盘面内容补算一次，让读取方
		// 永远能拿到可用的指纹，不必自己判断空值与回退。
		rec.SnapshotHash = SnapshotHash(rec.Chart)
	}
	if rec.Chart.ChartID == "" {
		rec.Chart.ChartID = rec.ChartID
	}
	if entropyJSON.Valid && entropyJSON.String != "" {
		var toss entropy.Toss
		if err := json.Unmarshal([]byte(entropyJSON.String), &toss); err == nil {
			rec.Entropy = &toss
		}
	}
	if at, err := time.Parse(time.RFC3339Nano, createdAt); err == nil {
		rec.CreatedAt = at
	}
	if rec.Chart.CreatedAt.IsZero() {
		rec.Chart.CreatedAt = rec.CreatedAt
	}
	if at, err := time.Parse(time.RFC3339Nano, outcomeAt); err == nil {
		rec.OutcomeAt = at
	}
	if at, err := time.Parse(time.RFC3339Nano, notesAt); err == nil {
		rec.NotesAt = at
	}
	return rec, nil
}

// formatReviewTime 把复盘时间戳写成列里存的值；零值写成空串。
func formatReviewTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

// SaveReview 覆盖一张盘的应验结论与本人批注，并返回更新后的记录。
// 盘面不存在时 found 为 false，不报错。
func (s *SQLite) SaveReview(chartID string, review Review) (Record, bool, error) {
	if chartID == "" {
		return Record{}, false, nil
	}
	res, err := s.db.ExecContext(context.Background(),
		`UPDATE charts SET outcome = ?, outcome_note = ?, outcome_at = ?, notes = ?, notes_at = ? WHERE chart_id = ?`,
		review.Outcome,
		review.OutcomeNote,
		formatReviewTime(review.OutcomeAt),
		review.Notes,
		formatReviewTime(review.NotesAt),
		chartID,
	)
	if err != nil {
		return Record{}, false, fmt.Errorf("更新复盘 %s: %w", chartID, err)
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return Record{}, false, nil
	}
	rec, ok := s.Get(chartID)
	return rec, ok, nil
}
