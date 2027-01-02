package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/store"
)

// 验案闭环的取值。前端用 hit / partial / miss / pending 四档，分别对应
// 应 / 半应 / 不应 / 未应；空串表示还没标。
var reviewOutcomes = map[string]bool{
	"":        true,
	"pending": true,
	"hit":     true,
	"partial": true,
	"miss":    true,
}

const (
	maxOutcomeNoteRunes = 2000
	maxNotesRunes       = 4000
)

// reviewRequest 是对复盘字段的部分更新：字段缺省（nil）表示不改这一项。
type reviewRequest struct {
	Outcome     *string `json:"outcome"`
	OutcomeNote *string `json:"outcome_note"`
	Notes       *string `json:"notes"`
}

// reviewView 随盘面返回给前端的复盘快照。
type reviewView struct {
	Outcome     string `json:"outcome,omitempty"`
	OutcomeNote string `json:"outcome_note,omitempty"`
	OutcomeAt   string `json:"outcome_at,omitempty"`
	Notes       string `json:"notes,omitempty"`
	NotesAt     string `json:"notes_at,omitempty"`
}

func reviewViewFromRecord(rec store.Record) *reviewView {
	if rec.Outcome == "" && rec.OutcomeNote == "" && rec.Notes == "" {
		return nil
	}
	v := &reviewView{
		Outcome:     rec.Outcome,
		OutcomeNote: rec.OutcomeNote,
		Notes:       rec.Notes,
	}
	if !rec.OutcomeAt.IsZero() {
		v.OutcomeAt = rec.OutcomeAt.UTC().Format(time.RFC3339)
	}
	if !rec.NotesAt.IsZero() {
		v.NotesAt = rec.NotesAt.UTC().Format(time.RFC3339)
	}
	return v
}

// handleSaveReview 更新一张盘的应验结论、复盘笔记与本人批注。
//
// 复盘只属于当前用户的本机数据：不调用模型、不进解读缓存，只落盘在盘面记录上。
// 解析、追问等既有接口不受影响；未带复盘字段的老记录读取时仍是空。
func (s *Server) handleSaveReview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rec, ok := s.store.Get(id)
	if !ok {
		writeAPIError(w, r, &apiError{Status: http.StatusNotFound, Code: 10301, Message: "盘面不存在"})
		return
	}

	var req reviewRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeAPIError(w, r, badRequest("请求体不是合法 JSON", nil))
		return
	}

	review := store.Review{
		Outcome:     rec.Outcome,
		OutcomeNote: rec.OutcomeNote,
		OutcomeAt:   rec.OutcomeAt,
		Notes:       rec.Notes,
		NotesAt:     rec.NotesAt,
	}
	now := s.now().UTC()
	reviewTouched := false

	if req.Outcome != nil {
		v := strings.TrimSpace(*req.Outcome)
		if !reviewOutcomes[v] {
			writeAPIError(w, r, badRequest("outcome 只能是 pending / hit / partial / miss", map[string]string{"outcome": v}))
			return
		}
		review.Outcome = v
		reviewTouched = true
	}
	if req.OutcomeNote != nil {
		note := strings.TrimSpace(*req.OutcomeNote)
		if utf8.RuneCountInString(note) > maxOutcomeNoteRunes {
			writeAPIError(w, r, badRequest("复盘笔记不得超过 2000 字", map[string]string{"outcome_note": "too long"}))
			return
		}
		review.OutcomeNote = note
		reviewTouched = true
	}
	if reviewTouched {
		if review.Outcome == "" && review.OutcomeNote == "" {
			review.OutcomeAt = time.Time{}
		} else {
			review.OutcomeAt = now
		}
	}
	if req.Notes != nil {
		notes := strings.TrimSpace(*req.Notes)
		if utf8.RuneCountInString(notes) > maxNotesRunes {
			writeAPIError(w, r, badRequest("本人批注不得超过 4000 字", map[string]string{"notes": "too long"}))
			return
		}
		review.Notes = notes
		if notes == "" {
			review.NotesAt = time.Time{}
		} else {
			review.NotesAt = now
		}
	}

	rs, ok := s.store.(store.ReviewStore)
	if !ok {
		writeAPIError(w, r, &apiError{
			Status:  http.StatusNotImplemented,
			Code:    10302,
			Message: "当前存储后端不支持保存复盘字段",
		})
		return
	}
	updated, found, err := rs.SaveReview(id, review)
	if err != nil {
		writeAPIError(w, r, &apiError{Status: http.StatusInternalServerError, Code: 20001, Message: "保存复盘失败"})
		return
	}
	if !found {
		writeAPIError(w, r, &apiError{Status: http.StatusNotFound, Code: 10301, Message: "盘面不存在"})
		return
	}
	writeOK(w, r, map[string]any{
		"chart_id": id,
		"review":   reviewViewFromRecord(updated),
	})
}
