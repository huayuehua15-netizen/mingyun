package ai

import (
	"context"
	"strings"
)

// RoutedResult 一次带备用线路的调用结果。
type RoutedResult struct {
	Result
	// Text 最终采用那条线路的完整正文。
	Text string
	// Client 实际产出这份结果的线路。
	Client *Client
	// Fallback 为 true 表示主线路失败后由备用线路完成。
	Fallback bool
	// PrimaryError 主线路的失败原因；没有切换时为 nil。
	PrimaryError error
}

// StreamWithFallback 先走主线路；主线路出现瞬时故障（见 IsRetryable）且备用线路
// 已配置时，用备用线路把同一个请求重跑一次。只切一次，不会在两条线路间来回重试。
//
// 返回的 Text 只包含最终采用线路的正文：主线路失败前已经吐出的片段被整体丢弃，
// 调用方可以放心先做盘面事实校验，再下发给浏览器。浏览器已经断开（ctx 结束）时
// 不再切备用，避免对着空连接继续烧 token。
func StreamWithFallback(ctx context.Context, primary, fallback *Client, messages []Message, maxTokens int) (RoutedResult, error) {
	text, result, err := streamToText(ctx, primary, messages, maxTokens)
	if err == nil {
		return RoutedResult{Result: result, Text: text, Client: primary}, nil
	}
	if !fallback.Enabled() || !IsRetryable(err) || ctx.Err() != nil {
		return RoutedResult{Result: result, Client: primary}, err
	}

	fbText, fbResult, fbErr := streamToText(ctx, fallback, messages, maxTokens)
	routed := RoutedResult{Result: fbResult, Text: fbText, Client: fallback, Fallback: true, PrimaryError: err}
	if fbErr != nil {
		routed.Text = ""
	}
	return routed, fbErr
}

func streamToText(ctx context.Context, c *Client, messages []Message, maxTokens int) (string, Result, error) {
	var raw strings.Builder
	result, err := c.Stream(ctx, messages, maxTokens, func(text string) error {
		raw.WriteString(text)
		return nil
	})
	if err != nil {
		return "", result, err
	}
	return raw.String(), result, nil
}
