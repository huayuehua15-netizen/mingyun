package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/ai"
	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/store"
	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

type interpretRequest struct {
	Question  string `json:"question"`
	Style     string `json:"style"`
	MaxTokens int    `json:"max_tokens"`
	// Force 为 true 表示用户点了「重新解读」，跳过缓存并换角度重写，
	// 成功后覆盖旧缓存。普通打开页面仍走缓存，避免重复扣费。
	Force bool `json:"force"`
}

type interpretMeta struct {
	MessageID string `json:"message_id"`
	Mode      string `json:"mode"`
	Model     string `json:"model"`
	Provider  string `json:"provider"`
	ChartID   string `json:"chart_id"`
	// Fallback 为 true 表示这条 meta 是切换到备用线路后补发的，Model / Provider 已是备用线路的。
	Fallback     bool   `json:"fallback,omitempty"`
	PrimaryModel string `json:"primary_model,omitempty"`
	// Cached 为 true 表示正文来自本地解读缓存，本次没有调用模型、没有消耗额度。
	Cached bool `json:"cached,omitempty"`
}

type interpretDelta struct {
	Text string `json:"text"`
}

type interpretDone struct {
	MessageID    string `json:"message_id"`
	FinishReason string `json:"finish_reason"`
}

type interpretError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// handleInterpret 首轮解读，SSE 流式返回。
//
// 有模型时走 OpenAI 兼容接口；没有模型时走离线摘要。两种模式共用同一套
// meta / delta / usage / done / error 事件，前端不需要分支。
func (s *Server) handleInterpret(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rec, ok := s.store.Get(id)
	if !ok {
		writeAPIError(w, r, &apiError{Status: http.StatusNotFound, Code: 10301, Message: "盘面不存在"})
		return
	}
	// 旧盘升级后可能缺少新加入的神煞/事实项；按 payload 重建一次完整 facts，
	// 只影响本次提示词与校验，不改数据库里的原盘。重建失败则沿用原 facts。
	if rec.Chart.Payload != nil {
		if err := restoreChartFacts(&rec.Chart); err != nil {
			log.Printf("interpret chart=%s refresh facts skipped: %v", rec.ChartID, err)
		}
	}

	var req interpretRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeAPIError(w, r, badRequest("请求体不是合法 JSON", nil))
		return
	}

	style := strings.TrimSpace(req.Style)
	if style == "" {
		style = "plain"
	}
	if style != "plain" && style != "classic" {
		writeAPIError(w, r, badRequest("style 只能是 plain 或 classic", map[string]string{"style": style}))
		return
	}

	rawQuestion := strings.TrimSpace(req.Question)
	if rawQuestion == "" {
		rawQuestion = strings.TrimSpace(rec.Question)
	}
	if rawQuestion == "" && (rec.Chart.Method == schema.MethodZiWei || rec.Chart.Method == schema.MethodBazi) {
		rawQuestion = "请以这张命盘，看整体格局、当下值得注意的方向。"
	}
	if rawQuestion == "" {
		writeAPIError(w, r, badRequest("请先填写所问之事", map[string]string{"question": "empty"}))
		return
	}
	if utf8.RuneCountInString(rawQuestion) > maxQuestionRunes {
		writeAPIError(w, r, badRequest("问题不得超过 1000 字", map[string]string{"question": "too long"}))
		return
	}
	question := ai.SanitizeQuestion(rawQuestion)

	messageID := newChartID()
	ctx := r.Context()
	client, fallback := s.currentAIClients()

	// 离线摘要由规则拼装，不调用模型，因此既不吃额度也不需要缓存。
	if client == nil || !client.Enabled() {
		if !startSSE(w, r) {
			return
		}
		flusher, _ := w.(http.Flusher)
		meta := interpretMeta{
			MessageID: messageID,
			Mode:      "offline",
			Model:     ai.OfflineModel,
			Provider:  "local",
			ChartID:   rec.ChartID,
		}
		if err := writeSSE(w, flusher, "meta", meta); err != nil {
			return
		}
		text := ai.BuildOfflineReading(rec.Chart, question)
		for _, chunk := range chunkRunes(text, 28) {
			select {
			case <-ctx.Done():
				return
			case <-time.After(18 * time.Millisecond):
			}
			if err := writeSSE(w, flusher, "delta", interpretDelta{Text: chunk}); err != nil {
				return
			}
		}
		_ = writeSSE(w, flusher, "done", interpretDone{MessageID: messageID, FinishReason: "offline"})
		s.recordTurn(store.KindReading, rec.ChartID, question, text, "offline", ai.OfflineModel, "local", messageID, ai.Usage{})
		return
	}

	meta := interpretMeta{
		MessageID: messageID,
		Mode:      "ai",
		Model:     client.Model(),
		Provider:  client.Provider(),
		ChartID:   rec.ChartID,
	}

	// 同一张盘、同一个问题、同一份提示词与同一个模型，产出是确定的：
	// 命中缓存就按原协议回放，既不调模型也不扣额度。这条路径放在额度检查
	// 之前，所以重复解读不会把用户当天的次数耗光。
	cacheKey := readingCacheKeyFor(rec.SnapshotHash, question, style, ai.PromptVersion, client.Model(), rec.Chart)
	cached, cacheHit := s.lookupReading(cacheKey)
	if cacheHit && !req.Force {
		if !startSSE(w, r) {
			return
		}
		flusher, _ := w.(http.Flusher)
		meta.Model = cached.Model
		meta.Provider = cached.Provider
		meta.Cached = true
		if err := writeSSE(w, flusher, "meta", meta); err != nil {
			return
		}
		if !s.replayReading(w, flusher, ctx, cached.Content) {
			return
		}
		_ = writeSSE(w, flusher, "done", interpretDone{MessageID: messageID, FinishReason: "cache"})
		s.bumpReadingHit(cacheKey)
		s.recordTurn(store.KindReading, rec.ChartID, question, cached.Content,
			"ai", cached.Model, cached.Provider, messageID, ai.Usage{})
		return
	}

	// 额度按「天 + 主体 + 类型」计数。默认不限额（见 quotaPolicy），
	// 所以自部署用户不受影响；设了上限才在这里拦。
	limit := s.quota.limitFor(store.UsageInterpret)
	if _, allowed := s.consumeQuota(r, store.UsageInterpret, limit); !allowed {
		writeAPIError(w, r, &apiError{Status: http.StatusForbidden, Code: 10201, Message: "今日解读次数已用完，明天再来。"})
		return
	}
	// 从这一刻起额度已占用；后续任何失败都要退还，避免用户为失败买单。
	releaseOnce := func() { s.releaseQuota(r, store.UsageInterpret, limit) }

	if !startSSE(w, r) {
		releaseOnce()
		return
	}
	flusher, _ := w.(http.Flusher)
	if err := writeSSE(w, flusher, "meta", meta); err != nil {
		releaseOnce()
		return
	}

	maxTokens := client.MaxTokens()
	if req.MaxTokens > 0 {
		maxTokens = req.MaxTokens
	}
	// 紫微/大六壬的盘面事实比六爻长，默认 1800 tokens 容易在末段被截断。
	// 放开篇幅后同步抬高地板，否则“写长”会先撞到 token 上限。
	switch rec.Chart.Method {
	case schema.MethodLiuYao:
		if maxTokens < 4200 {
			maxTokens = 4200
		}
	case schema.MethodZiWei:
		if maxTokens < 4800 {
			maxTokens = 4800
		}
	case schema.MethodBazi:
		if maxTokens < 4800 {
			maxTokens = 4800
		}
	case schema.MethodDaLiuRen:
		if maxTokens < 4000 {
			maxTokens = 4000
		}
	case schema.MethodQiMen:
		if maxTokens < 4600 {
			maxTokens = 4600
		}
	case schema.MethodMeiHua:
		if maxTokens < 4000 {
			maxTokens = 4000
		}
	case schema.MethodXiaoLiuRen:
		if maxTokens < 3200 {
			maxTokens = 3200
		}
	}
	if maxTokens > 8192 {
		maxTokens = 8192
	}

	previous := ""
	if req.Force && cacheHit {
		previous = cached.Content
	}
	// 重新解读抬温重写：低温只会同义改写，抬到 0.9 并配合轮换的主视角，
	// 让每一版在措辞和论证顺序上真正不同。模型与线路不变。
	if req.Force {
		client = client.RefreshVariant()
		fallback = fallback.RefreshVariant()
	}
	prior := s.priorReadingDigests(rec.ChartID, previous)
	messages := ai.BuildMessagesRefresh(rec.Chart, question, style, previous, prior)

	// 先缓冲完整输出并做盘面事实校验，避免模型编造的卦名、动爻或干支
	// 已经流到浏览器之后才被发现。校验通过后再按原 SSE 协议分片下发。
	// 主线路 429 / 超时 / 5xx 时在这里自动切备用线路：浏览器只会收到最终
	// 采用那条线路的正文，切换后补发一条 meta 告知实际的模型。
	routed, err := ai.StreamWithFallback(ctx, client, fallback, messages, maxTokens)
	if err != nil {
		log.Printf("interpret chart=%s error=%v primary_error=%v", rec.ChartID, err, routed.PrimaryError)
		releaseOnce()
		_ = writeSSE(w, flusher, "error", interpretError{Code: 30001, Message: interpretFailureText(err, routed.Fallback)})
		return
	}
	if routed.Fallback {
		log.Printf("interpret chart=%s primary model=%s failed (%v), switched to fallback model=%s",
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

	// 空话重写：命中「时机未到」一类套话时，用同一线路重写一次。只换更干净的
	// 版本，重写失败或没有改善就保留首版，不让用户看到错误页。
	if issues := ai.QualityIssues(routed.Text); len(issues) > 0 {
		log.Printf("interpret chart=%s quality retry: %s", rec.ChartID, strings.Join(issues, "；"))
		retry, retryErr := ai.StreamWithFallback(ctx, routed.Client, nil, ai.AppendQualityReminder(messages, issues), maxTokens)
		if retryErr == nil && len(ai.QualityIssues(retry.Text)) < len(issues) {
			routed.Text = retry.Text
			routed.Usage = retry.Usage
			routed.FinishReason = retry.FinishReason
		}
	}

	if issues := ai.AuditReading(routed.Text, rec.Chart); len(issues) > 0 {
		log.Printf("interpret chart=%s audit rejected: %s", rec.ChartID, strings.Join(issues, "；"))
		// 不让用户为模型的越界买单：带着具体问题重写一次，仍不过才拦截。
		retry, retryErr := ai.StreamWithFallback(ctx, routed.Client, nil, ai.AppendAuditReminder(messages, issues), maxTokens)
		if retryErr == nil && len(ai.AuditReading(retry.Text, rec.Chart)) == 0 {
			log.Printf("interpret chart=%s audit repair ok", rec.ChartID)
			routed.Text = retry.Text
			routed.Usage = retry.Usage
			routed.FinishReason = retry.FinishReason
		} else {
			if retryErr != nil {
				log.Printf("interpret chart=%s audit repair failed: %v", rec.ChartID, retryErr)
			} else {
				log.Printf("interpret chart=%s audit repair still rejected: %s", rec.ChartID, strings.Join(ai.AuditReading(retry.Text, rec.Chart), "；"))
			}
			releaseOnce()
			_ = writeSSE(w, flusher, "error", interpretError{
				Code:    30002,
				Message: "解读未通过盘面事实校验，已拦截。请重试，或稍后使用离线摘要。",
			})
			return
		}
	}

	text := routed.Text

	// 雷同拦截：仅对「重新解读」生效。抬温 + 轮换主视角后仍与上一版论证高度
	// 重合，说明模型只是同义改写。再重写一次并换论证骨架；重写结果必须同时
	// 「更不同」且「仍通过事实校验」才采用，否则保留上一版已通过校验的正文，
	// 绝不为了求新把未校验的文本发给用户。
	if req.Force && previous != "" {
		if ratio := ai.SimilarityRatio(text, previous); ai.NeedsDivergenceRepair(ratio) {
			log.Printf("interpret chart=%s divergence retry: 与上一版论证重合 %.0f%%", rec.ChartID, ratio*100)
			retry, retryErr := ai.StreamWithFallback(ctx, routed.Client, nil, ai.AppendDivergenceReminder(messages, ratio), maxTokens)
			if retryErr == nil && len(ai.AuditReading(retry.Text, rec.Chart)) == 0 &&
				ai.SimilarityRatio(retry.Text, previous) < ratio {
				log.Printf("interpret chart=%s divergence repaired", rec.ChartID)
				text = retry.Text
				routed.Usage = retry.Usage
				routed.FinishReason = retry.FinishReason
			} else if retryErr != nil {
				log.Printf("interpret chart=%s divergence repair failed: %v", rec.ChartID, retryErr)
			} else {
				log.Printf("interpret chart=%s divergence repair kept original (still similar or audit fail)", rec.ChartID)
			}
		}
	}

	for _, chunk := range chunkRunes(text, 28) {
		select {
		case <-ctx.Done():
			return
		case <-time.After(18 * time.Millisecond):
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

	// 正文已经流到浏览器之后再落库与写缓存：写库失败不会影响这次解读，
	// 只影响下次打开旧盘时能否从服务端还原、以及能否省下这一次模型调用。
	s.recordTurn(store.KindReading, rec.ChartID, question, text,
		"ai", meta.Model, meta.Provider, messageID, routed.Usage)
	s.storeReading(cacheKey, store.Reading{
		ChartID:       rec.ChartID,
		Method:        string(rec.Chart.Method),
		SnapshotHash:  rec.SnapshotHash,
		Question:      question,
		Style:         style,
		PromptVersion: ai.PromptVersion,
		Content:       text,
		Mode:          "ai",
		Model:         meta.Model,
		Provider:      meta.Provider,
		PromptTokens:  routed.Usage.PromptTokens,
		OutputTokens:  routed.Usage.CompletionTokens,
	})
}

// interpretFailureText 把主线路 / 备用线路的失败翻成可展示的话。
// 两条线路都失败时不再复述某一条的错误细节，避免把“备用线路鉴权失败”说成全部原因。
func interpretFailureText(err error, fallbackTried bool) string {
	if fallbackTried {
		if errors.Is(err, context.DeadlineExceeded) {
			return "主线路与备用线路都响应超时，请稍后重试。"
		}
		return "主线路与备用线路都未接通，请检查模型设置后重试。"
	}
	return interpretErrorText(err)
}

// interpretErrorText 把上游错误翻成可展示的话，不把内网地址、原始响应带给浏览器。
func interpretErrorText(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "模型响应超时，请稍后重试。"
	case strings.Contains(err.Error(), "401"), strings.Contains(err.Error(), "403"), strings.Contains(err.Error(), "鉴权"):
		return "模型服务鉴权失败，请检查模型 Key 与接入配置。"
	case strings.Contains(err.Error(), "模型服务返回"):
		return "模型服务返回错误，请查看服务端日志。"
	default:
		return "模型服务暂时不可用，请稍后重试。"
	}
}

func writeSSE(w http.ResponseWriter, flusher http.Flusher, event string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data); err != nil {
		return err
	}
	flusher.Flush()
	return nil
}

func chunkRunes(s string, size int) []string {
	if size <= 0 {
		size = 1
	}
	runes := []rune(s)
	out := make([]string, 0, (len(runes)+size-1)/size)
	for i := 0; i < len(runes); i += size {
		end := i + size
		if end > len(runes) {
			end = len(runes)
		}
		out = append(out, string(runes[i:end]))
	}
	return out
}
