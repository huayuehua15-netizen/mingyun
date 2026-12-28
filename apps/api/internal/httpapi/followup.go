package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/ai"
	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/store"
	"github.com/huayuehua15-netizen/mingyun/paipan/bazi"
	"github.com/huayuehua15-netizen/mingyun/paipan/daliuren"
	"github.com/huayuehua15-netizen/mingyun/paipan/liuyao"
	"github.com/huayuehua15-netizen/mingyun/paipan/meihua"
	"github.com/huayuehua15-netizen/mingyun/paipan/qimen"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
	"github.com/huayuehua15-netizen/mingyun/paipan/xiaoliuren"
	"github.com/huayuehua15-netizen/mingyun/paipan/ziwei"
)

const maxFollowupRounds = 6

type followupTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type followupRequest struct {
	Message   string         `json:"message"`
	History   []followupTurn `json:"history"`
	Chart     *schema.Chart  `json:"chart"`
	Style     string         `json:"style"`
	MaxTokens int            `json:"max_tokens"`
}

// handleFollowup 在同一张盘内追问，SSE 流式返回。
//
// 正常情况下按 chart_id 从服务端内存取盘；如果 API 重启导致旧盘不在内存，
// 允许请求携带本地保存的 chart 快照恢复上下文。快照只用于构造提示词，
// 不会写回 store，也不会改变盘面事实。
func (s *Server) handleFollowup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req followupRequest
	r.Body = http.MaxBytesReader(w, r.Body, 3<<20)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeAPIError(w, r, badRequest("请求体不是合法 JSON", nil))
		return
	}

	rec, found := s.store.Get(id)
	if !found {
		if req.Chart == nil || len(req.Chart.Facts) == 0 || req.Chart.Payload == nil {
			writeAPIError(w, r, &apiError{Status: http.StatusNotFound, Code: 10301, Message: "盘面不存在或已失效，请重新起卦/起课/排盘"})
			return
		}
		if req.Chart.ChartID != "" && req.Chart.ChartID != id {
			writeAPIError(w, r, badRequest("chart_id 与盘面快照不一致", map[string]string{"chart_id": req.Chart.ChartID}))
			return
		}
		if err := restoreChartFacts(req.Chart); err != nil {
			writeAPIError(w, r, badRequest("盘面快照无法恢复完整事实", map[string]string{"chart": "invalid payload"}))
			return
		}
		req.Chart.ChartID = id
		rec = store.Record{ChartID: id, Chart: *req.Chart}
	} else if rec.Chart.Payload != nil {
		// 旧盘缺少后加的神煞等事实时，在本次追问前按 payload 重建；失败则沿用原 facts。
		if err := restoreChartFacts(&rec.Chart); err != nil {
			log.Printf("followup chart=%s refresh facts skipped: %v", rec.ChartID, err)
		}
	}

	style := strings.TrimSpace(req.Style)
	if style == "" {
		style = "plain"
	}
	if style != "plain" && style != "classic" {
		writeAPIError(w, r, badRequest("style 只能是 plain 或 classic", map[string]string{"style": style}))
		return
	}

	rawQuestion := strings.TrimSpace(req.Message)
	if rawQuestion == "" {
		writeAPIError(w, r, badRequest("请先填写追问", map[string]string{"message": "empty"}))
		return
	}
	if utf8.RuneCountInString(rawQuestion) > maxQuestionRunes {
		writeAPIError(w, r, badRequest("追问不得超过 1000 字", map[string]string{"message": "too long"}))
		return
	}
	question := ai.SanitizeQuestion(rawQuestion)

	history, userTurns := normalizeFollowupHistory(req.History)
	if userTurns >= maxFollowupRounds {
		writeAPIError(w, r, badRequest("这张盘已追问 6 轮，建议另起一卦/课/盘", map[string]string{"history": "round limit"}))
		return
	}

	client, fallback := s.currentAIClients()
	if client == nil || !client.Enabled() {
		writeAPIError(w, r, &apiError{Status: http.StatusServiceUnavailable, Code: 30003, Message: "当前未配置模型，无法追问；首轮离线摘要仍可查看。"})
		return
	}

	// 追问只占额度、不做缓存：同一句话在不同对话上下文里的答案本就不同，
	// 缓存反而会给出与当前上下文脱节的回复。
	limit := s.quota.limitFor(store.UsageFollowup)
	if _, allowed := s.consumeQuota(r, store.UsageFollowup, limit); !allowed {
		writeAPIError(w, r, &apiError{Status: http.StatusForbidden, Code: 10201, Message: "今日追问次数已用完，明天再来。"})
		return
	}
	releaseOnce := func() { s.releaseQuota(r, store.UsageFollowup, limit) }

	if !startSSE(w, r) {
		releaseOnce()
		return
	}
	flusher, _ := w.(http.Flusher)

	messageID := newChartID()
	ctx := r.Context()

	meta := interpretMeta{
		MessageID: messageID,
		Mode:      "ai",
		Model:     client.Model(),
		Provider:  client.Provider(),
		ChartID:   rec.ChartID,
	}
	if err := writeSSE(w, flusher, "meta", meta); err != nil {
		releaseOnce()
		return
	}

	maxTokens := client.MaxTokens()
	if req.MaxTokens > 0 {
		maxTokens = req.MaxTokens
	}
	// 追问也可能一次问多个方面（性格、工作、财运、感情、应期），默认 1800
	// tokens 会在后半段被截断，表现成“说一半/只给结论不给依据”。抬高地板，
	// 同时保留 4200 上限，避免模型借追问写成整篇新解读。
	if maxTokens < 3000 {
		maxTokens = 3000
	}
	if maxTokens > 4200 {
		maxTokens = 4200
	}

	messages := ai.BuildFollowupMessages(rec.Chart, history, question, style)

	// 和首轮解读一样，先缓冲完整回答再做事实校验，避免编造的爻位或干支
	// 已经流到前端。追问的校验不要求四段标题。主线路瞬时故障时自动切备用线路。
	routed, err := ai.StreamWithFallback(ctx, client, fallback, messages, maxTokens)
	if err != nil {
		log.Printf("followup chart=%s error=%v primary_error=%v", rec.ChartID, err, routed.PrimaryError)
		releaseOnce()
		_ = writeSSE(w, flusher, "error", interpretError{Code: 30001, Message: interpretFailureText(err, routed.Fallback)})
		return
	}
	if routed.Fallback {
		log.Printf("followup chart=%s primary model=%s failed (%v), switched to fallback model=%s",
			rec.ChartID, meta.Model, routed.PrimaryError, routed.Client.Model())
		meta.PrimaryModel = meta.Model
		meta.Model = routed.Client.Model()
		meta.Provider = routed.Client.Provider()
		meta.Fallback = true
		if err := writeSSE(w, flusher, "meta", meta); err != nil {
			releaseOnce()
			return
		}
	}

	if issues := ai.QualityIssues(routed.Text); len(issues) > 0 {
		log.Printf("followup chart=%s quality retry: %s", rec.ChartID, strings.Join(issues, "；"))
		retry, retryErr := ai.StreamWithFallback(ctx, routed.Client, nil, ai.AppendQualityReminder(messages, issues), maxTokens)
		if retryErr == nil && len(ai.QualityIssues(retry.Text)) < len(issues) {
			routed.Text = retry.Text
			routed.Usage = retry.Usage
			routed.FinishReason = retry.FinishReason
		}
	}

	if issues := ai.AuditFollowup(routed.Text, rec.Chart); len(issues) > 0 {
		log.Printf("followup chart=%s audit rejected: %s", rec.ChartID, strings.Join(issues, "；"))
		retry, retryErr := ai.StreamWithFallback(ctx, routed.Client, nil, ai.AppendAuditReminder(messages, issues), maxTokens)
		if retryErr == nil && len(ai.AuditFollowup(retry.Text, rec.Chart)) == 0 {
			log.Printf("followup chart=%s audit repair ok", rec.ChartID)
			routed.Text = retry.Text
			routed.Usage = retry.Usage
			routed.FinishReason = retry.FinishReason
		} else {
			if retryErr != nil {
				log.Printf("followup chart=%s audit repair failed: %v", rec.ChartID, retryErr)
			}
			releaseOnce()
			_ = writeSSE(w, flusher, "error", interpretError{
				Code:    30002,
				Message: "追问未通过盘面事实校验，已拦截。请换个问法，或重新解读这张盘。",
			})
			return
		}
	}

	text := routed.Text
	for _, chunk := range chunkRunes(text, 24) {
		select {
		case <-ctx.Done():
			return
		case <-time.After(14 * time.Millisecond):
		}
		if err := writeSSE(w, flusher, "delta", interpretDelta{Text: chunk}); err != nil {
			return
		}
	}

	if routed.Usage.PromptTokens > 0 || routed.Usage.CompletionTokens > 0 {
		if err := writeSSE(w, flusher, "usage", routed.Usage); err != nil {
			return
		}
	}
	finish := routed.FinishReason
	if finish == "" {
		finish = "stop"
	}
	_ = writeSSE(w, flusher, "done", interpretDone{MessageID: messageID, FinishReason: finish})

	s.recordTurn(store.KindFollowup, rec.ChartID, question, text,
		"ai", meta.Model, meta.Provider, messageID, routed.Usage)
}

func normalizeFollowupHistory(in []followupTurn) ([]ai.DialogueTurn, int) {
	out := make([]ai.DialogueTurn, 0, len(in))
	userTurns := 0
	for _, turn := range in {
		role := strings.TrimSpace(turn.Role)
		content := sanitizeDialogue(turn.Content)
		if content == "" || (role != "user" && role != "assistant") {
			continue
		}
		if role == "user" {
			userTurns++
		}
		out = append(out, ai.DialogueTurn{Role: role, Content: content})
	}
	if len(out) > 12 {
		out = out[len(out)-12:]
	}
	return out, userTurns
}

func sanitizeDialogue(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\x00", "")
	s = strings.ReplaceAll(s, "<<<", "‹‹‹")
	s = strings.ReplaceAll(s, ">>>", "›››")
	runes := []rune(s)
	if len(runes) > 2500 {
		s = string(runes[:2500])
	}
	return s
}

// restoreChartFacts 从本地盘面快照的 payload 重建完整 facts。前端正常起卦
// 只拿到 core facts；若服务端内存已丢失，直接拿 core facts 做追问校验会
// 误判模型提到的爻位干支为“事实之外”。这里按原引擎规则重建一次。
func restoreChartFacts(chart *schema.Chart) error {
	raw, err := json.Marshal(chart.Payload)
	if err != nil {
		return err
	}

	switch chart.Method {
	case schema.MethodDaLiuRen:
		var payload daliuren.Payload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		if len(payload.TianPan) != 12 || len(payload.SiKe) != 4 || len(payload.SanChuan) != 3 {
			return errors.New("大六壬盘面快照不完整")
		}
		facts := daliuren.BuildFacts(payload)
		if len(facts) == 0 {
			return errors.New("大六壬盘面快照重建 facts 为空")
		}
		chart.Facts = facts
	case schema.MethodZiWei:
		var payload ziwei.Payload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		if len(payload.Palaces) != 12 || !payload.MingGong.Valid() {
			return errors.New("紫微盘面快照不完整")
		}
		facts := ziwei.BuildFacts(payload)
		if len(facts) == 0 {
			return errors.New("紫微盘面快照重建 facts 为空")
		}
		chart.Facts = facts
	case schema.MethodXiaoLiuRen:
		var payload xiaoliuren.Payload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		if len(payload.SixPalaces) != 6 || payload.FinalPalace.Name == "" {
			return errors.New("小六壬盘面快照不完整")
		}
		facts := xiaoliuren.BuildFacts(payload)
		if len(facts) == 0 {
			return errors.New("小六壬盘面快照重建 facts 为空")
		}
		chart.Facts = facts
	case schema.MethodMeiHua:
		var payload meihua.Payload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		if payload.BenGua.Name == "" || payload.MovingLine < 1 || payload.MovingLine > 6 {
			return errors.New("梅花易数盘面快照不完整")
		}
		facts := meihua.BuildFacts(payload)
		if len(facts) == 0 {
			return errors.New("梅花易数盘面快照重建 facts 为空")
		}
		chart.Facts = facts
	case schema.MethodQiMen:
		var payload qimen.Payload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		if len(payload.Palaces) != 9 || payload.ZhiFu == "" {
			return errors.New("奇门遁甲盘面快照不完整")
		}
		facts := qimen.BuildFacts(payload)
		if len(facts) == 0 {
			return errors.New("奇门遁甲盘面快照重建 facts 为空")
		}
		chart.Facts = facts
	case schema.MethodBazi:
		var payload bazi.Payload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		if payload.DayMaster == "" || payload.Pillars[2].GanZhi == "" {
			return errors.New("八字盘面快照不完整")
		}
		facts := bazi.BuildFacts(payload)
		if len(facts) == 0 {
			return errors.New("八字盘面快照重建 facts 为空")
		}
		chart.Facts = facts
	default:
		var payload liuyao.Payload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		if payload.GuaName == "" || len(payload.Lines) == 0 {
			return errors.New("盘面快照缺少卦名或六爻")
		}
		facts := liuyao.BuildFacts(payload)
		if len(facts) == 0 {
			return errors.New("盘面快照重建 facts 为空")
		}
		chart.Facts = facts
	}
	return nil
}
