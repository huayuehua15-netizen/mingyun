package store

import (
	"crypto/rand"
	"fmt"
	"time"
)

// 消息角色与类型。首轮解读与追问都落成消息，前端重新打开一张旧盘时
// 可以按 chart_id 一次取回完整的对话记录，不需要依赖浏览器本地存档。
const (
	// RoleUser 用户提问。首轮解读的问题与每次追问都记一条。
	RoleUser = "user"
	// RoleAssistant 模型回答。首轮解读与追问的回答都记一条。
	RoleAssistant = "assistant"

	// KindReading 首轮解读。
	KindReading = "reading"
	// KindFollowup 盘内追问。
	KindFollowup = "followup"
)

// Message 一条对话消息。
//
// 用量字段直接记在消息上，不再单独维护一张按天汇总的表：需要日额度时
// 用 `SELECT date(created_at), SUM(...) GROUP BY 1` 现算即可，避免两处
// 数据不一致。单表按天扫描的量级远小于盘面表本身。
type Message struct {
	MessageID string `json:"message_id"`
	ChartID   string `json:"chart_id"`
	Seq       int    `json:"seq"`
	Role      string `json:"role"`
	Kind      string `json:"kind"`
	Content   string `json:"content"`
	// Mode 取 ai 或 offline；用户消息固定为空。
	Mode         string    `json:"mode,omitempty"`
	Model        string    `json:"model,omitempty"`
	Provider     string    `json:"provider,omitempty"`
	PromptTokens int       `json:"prompt_tokens,omitempty"`
	OutputTokens int       `json:"output_tokens,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// MessageStore 对话消息存储接口。
//
// 这是一个可选能力：只有 SQLite 实现它。文件存储与内存存储没有实现，
// 调用方用类型断言判断，取不到就当作「不打日志、不做历史回放」，
// 老部署的降级路径完全不受影响。
type MessageStore interface {
	// SaveMessage 追加一条消息，Seq 由存储侧按 chart_id 分配。
	SaveMessage(Message) (Message, error)
	// ListMessages 按写入顺序（自旧到新）返回一张盘的全部消息。
	ListMessages(chartID string) ([]Message, error)
}

// newMessageID 生成 UUID v4。与 httpapi.newChartID 保持同样的格式，
// 但放在存储包内，让未带 ID 的写入也能落到唯一键上。
func newMessageID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("msg-%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant RFC 4122
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
