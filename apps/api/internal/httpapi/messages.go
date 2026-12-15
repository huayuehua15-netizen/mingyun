package httpapi

import (
	"log"
	"net/http"
	"time"

	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/ai"
	"github.com/huayuehua15-netizen/mingyun/apps/api/internal/store"
)

// messageStore 返回当前部署可用的消息存储。
//
// 只有 SQLite 后端实现 MessageStore；文件与内存后端没有实现，此时
// 解读照常工作，只是不落库、不提供历史回放。用类型断言而不是给
// ChartStore 加方法，是为了让老部署与测试替身不需要跟着改。
func (s *Server) messageStore() (store.MessageStore, bool) {
	ms, ok := s.store.(store.MessageStore)
	return ms, ok
}

// recordTurn 把一轮问答落库。
//
// 只记录成功的轮次：解读与追问都是先缓冲全文、通过事实校验后才下发，
// 走到这里说明这一轮确实产出过内容。失败轮次不落库，与前端
// buildFollowupHistory 只收 status === 'done' 的口径一致。
//
// answerID 沿用已经发给浏览器的 message_id，让前端本地记录与服务端
// 历史能对上同一条回答，重新打开旧盘时不会出现两份内容。
func (s *Server) recordTurn(kind, chartID, question, answer, mode, model, provider, answerID string, usage ai.Usage) {
	ms, ok := s.messageStore()
	if !ok {
		return
	}
	now := s.now()

	userMsg := store.Message{
		ChartID:   chartID,
		Role:      store.RoleUser,
		Kind:      kind,
		Content:   question,
		CreatedAt: now,
	}
	answerMsg := store.Message{
		MessageID:    answerID,
		ChartID:      chartID,
		Role:         store.RoleAssistant,
		Kind:         kind,
		Content:      answer,
		Mode:         mode,
		Model:        model,
		Provider:     provider,
		PromptTokens: usage.PromptTokens,
		OutputTokens: usage.CompletionTokens,
		CreatedAt:    now,
	}

	// 先用户后回答，保证 msg_seq 的先后顺序与对话一致。
	if _, err := ms.SaveMessage(userMsg); err != nil {
		log.Printf("记录提问 chart=%s kind=%s error=%v", chartID, kind, err)
		return
	}
	if _, err := ms.SaveMessage(answerMsg); err != nil {
		log.Printf("记录回答 chart=%s kind=%s error=%v", chartID, kind, err)
	}
}

// messageView 是对外暴露的消息视图。
type messageView struct {
	MessageID    string `json:"message_id"`
	Role         string `json:"role"`
	Kind         string `json:"kind"`
	Content      string `json:"content"`
	Mode         string `json:"mode,omitempty"`
	Model        string `json:"model,omitempty"`
	Provider     string `json:"provider,omitempty"`
	PromptTokens int    `json:"prompt_tokens,omitempty"`
	OutputTokens int    `json:"output_tokens,omitempty"`
	CreatedAt    string `json:"created_at"`
}

type listMessagesResponse struct {
	ChartID string        `json:"chart_id"`
	Items   []messageView `json:"items"`
}

// handleListMessages 返回一张盘在服务端保存的全部对话记录。
//
// 前端重新打开旧盘时用它在没有本地存档的情况下还原解读与追问；
// 存储不支持消息表时返回空列表而不是报错，老部署行为不变。
func (s *Server) handleListMessages(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := s.store.Get(id); !ok {
		writeAPIError(w, r, &apiError{Status: http.StatusNotFound, Code: 10301, Message: "盘面不存在"})
		return
	}

	resp := listMessagesResponse{ChartID: id, Items: []messageView{}}
	ms, ok := s.messageStore()
	if !ok {
		writeOK(w, r, resp)
		return
	}
	msgs, err := ms.ListMessages(id)
	if err != nil {
		log.Printf("读取对话记录 chart=%s error=%v", id, err)
		writeAPIError(w, r, &apiError{Status: http.StatusInternalServerError, Code: 20001, Message: "读取对话记录失败"})
		return
	}
	for _, m := range msgs {
		createdAt := ""
		if !m.CreatedAt.IsZero() {
			createdAt = m.CreatedAt.Format(time.RFC3339)
		}
		resp.Items = append(resp.Items, messageView{
			MessageID:    m.MessageID,
			Role:         m.Role,
			Kind:         m.Kind,
			Content:      m.Content,
			Mode:         m.Mode,
			Model:        m.Model,
			Provider:     m.Provider,
			PromptTokens: m.PromptTokens,
			OutputTokens: m.OutputTokens,
			CreatedAt:    createdAt,
		})
	}
	writeOK(w, r, resp)
}
