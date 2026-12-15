package httpapi

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/store"
)

// 解读缓存的读写与回放。
//
// 回放必须复用与实时生成完全相同的 SSE 事件序列（delta 分片 + done），
// 否则前端要写两套渲染逻辑；唯一的区别是多带一个 meta.cached 标记，
// 让界面可以显示「复用上次解读」。

// startSSE 写 SSE 响应头。
//
// 所有流式接口都从这里起步：非流式客户端（httptest 的默认 ResponseRecorder
// 之外还有反代）返回 false，调用方直接收手，不要继续写。
func startSSE(w http.ResponseWriter, r *http.Request) bool {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeAPIError(w, r, &apiError{Status: http.StatusInternalServerError, Code: 20001, Message: "当前连接不支持流式输出"})
		return false
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()
	return true
}

// lookupReading 读缓存。缓存不可用或未命中都返回 false，调用方照常走模型。
func (s *Server) lookupReading(key string) (store.Reading, bool) {
	if key == "" {
		return store.Reading{}, false
	}
	cache := s.readingCache()
	if cache == nil {
		return store.Reading{}, false
	}
	return cache.GetReading(key)
}

// storeReading 写缓存。键为空（盘面指纹算不出来）或后端不支持时静默跳过。
func (s *Server) storeReading(key string, r store.Reading) {
	if key == "" || r.Content == "" {
		return
	}
	cache := s.readingCache()
	if cache == nil {
		return
	}
	r.CacheKey = key
	if err := cache.SaveReading(r); err != nil {
		log.Printf("写入解读缓存失败: %v", err)
	}
}

// bumpReadingHit 命中计数加一，失败只影响统计。
func (s *Server) bumpReadingHit(key string) {
	cache := s.readingCache()
	if cache == nil {
		return
	}
	if err := cache.BumpReadingHit(key); err != nil {
		log.Printf("累加缓存命中失败: %v", err)
	}
}

// replayReading 把缓存的正文按实时生成的节奏分片回放。
//
// 返回 false 表示客户端中途断开，调用方应立即停止，不要再写 done
// 或落库——那种情况下这次「解读」并没有真正完成。
func (s *Server) replayReading(w http.ResponseWriter, flusher http.Flusher, ctx context.Context, text string) bool {
	for _, chunk := range chunkRunes(text, 28) {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(18 * time.Millisecond):
		}
		if err := writeSSE(w, flusher, "delta", interpretDelta{Text: chunk}); err != nil {
			return false
		}
	}
	return true
}
