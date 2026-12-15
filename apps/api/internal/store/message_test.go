package store

import (
	"path/filepath"
	"testing"
)

func TestSQLiteSaveAndListMessages(t *testing.T) {
	s := newTestSQLite(t)

	first, err := s.SaveMessage(Message{
		ChartID: "chart-1",
		Role:    RoleUser,
		Kind:    KindReading,
		Content: "这次考试能否通过",
	})
	if err != nil {
		t.Fatalf("写入提问: %v", err)
	}
	if first.Seq != 1 {
		t.Fatalf("首条消息 seq = %d，期望 1", first.Seq)
	}
	if first.MessageID == "" {
		t.Fatal("未指定 message_id 时应自动生成")
	}

	answer, err := s.SaveMessage(Message{
		ChartID:      "chart-1",
		Role:         RoleAssistant,
		Kind:         KindReading,
		Content:      "盘面所列即为依据。",
		Mode:         "ai",
		Model:        "deepseek-chat",
		Provider:     "api.deepseek.com",
		PromptTokens: 1200,
		OutputTokens: 800,
	})
	if err != nil {
		t.Fatalf("写入回答: %v", err)
	}
	if answer.Seq != 2 {
		t.Fatalf("第二条消息 seq = %d，期望 2", answer.Seq)
	}

	// 另一张盘从 1 重新计数。
	if _, err := s.SaveMessage(Message{ChartID: "chart-2", Role: RoleUser, Kind: KindReading, Content: "另一张盘"}); err != nil {
		t.Fatalf("写入另一张盘: %v", err)
	}

	got, err := s.ListMessages("chart-1")
	if err != nil {
		t.Fatalf("读取消息: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("chart-1 消息数 = %d，期望 2", len(got))
	}
	if got[0].Role != RoleUser || got[0].Content != "这次考试能否通过" {
		t.Fatalf("首条消息 = %+v", got[0])
	}
	if got[1].Mode != "ai" || got[1].Model != "deepseek-chat" || got[1].PromptTokens != 1200 || got[1].OutputTokens != 800 {
		t.Fatalf("回答消息用量丢失: %+v", got[1])
	}
	if got[1].CreatedAt.IsZero() {
		t.Fatal("回答消息缺 created_at")
	}

	other, err := s.ListMessages("chart-2")
	if err != nil {
		t.Fatalf("读取第二张盘: %v", err)
	}
	if len(other) != 1 || other[0].Seq != 1 {
		t.Fatalf("第二张盘消息 = %+v", other)
	}

	empty, err := s.ListMessages("chart-none")
	if err != nil {
		t.Fatalf("读取不存在的盘: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("不存在的盘应返回空列表，实际 %d 条", len(empty))
	}
}

// TestSQLiteSaveMessageIsIdempotent 守住重复写入同一 message_id 的幂等性：
// 前端重试同一请求时历史里不应出现两条一样的回答。
func TestSQLiteSaveMessageIsIdempotent(t *testing.T) {
	s := newTestSQLite(t)

	rec := Message{
		MessageID: "msg-fixed",
		ChartID:   "chart-1",
		Role:      RoleAssistant,
		Kind:      KindReading,
		Content:   "同一条回答",
	}
	first, err := s.SaveMessage(rec)
	if err != nil {
		t.Fatalf("首次写入: %v", err)
	}
	second, err := s.SaveMessage(rec)
	if err != nil {
		t.Fatalf("重复写入不应报错: %v", err)
	}
	if first.Seq != second.Seq {
		t.Fatalf("重复写入的 seq 应一致：%d vs %d", first.Seq, second.Seq)
	}

	got, err := s.ListMessages("chart-1")
	if err != nil {
		t.Fatalf("读取消息: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("重复写入后消息数 = %d，期望 1", len(got))
	}
}

// TestSQLiteMessagesSurviveReopen 确认对话记录与盘面一样跨进程留存。
func TestSQLiteMessagesSurviveReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mingyun.db")

	first, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("首次打开: %v", err)
	}
	if _, err := first.SaveMessage(Message{ChartID: "chart-1", Role: RoleUser, Kind: KindFollowup, Content: "近期应注意什么"}); err != nil {
		t.Fatalf("写入: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("关闭: %v", err)
	}

	second, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("重新打开: %v", err)
	}
	t.Cleanup(func() { _ = second.Close() })

	got, err := second.ListMessages("chart-1")
	if err != nil {
		t.Fatalf("读取: %v", err)
	}
	if len(got) != 1 || got[0].Content != "近期应注意什么" || got[0].Kind != KindFollowup {
		t.Fatalf("重启后消息 = %+v", got)
	}
}

func TestSQLiteSaveMessageRejectsEmptyChartID(t *testing.T) {
	s := newTestSQLite(t)
	if _, err := s.SaveMessage(Message{Role: RoleUser, Content: "孤儿消息"}); err == nil {
		t.Fatal("chart_id 为空时应报错")
	}
}
