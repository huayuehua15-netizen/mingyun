package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/huayuehua15-netizen/mingyun/paipan/schema"
)

// SnapshotHash 计算一张盘的内容指纹。
//
// 只覆盖决定盘面内容的字段：术数、引擎版本、流派、payload。chart_id 与
// created_at 每排一次就不同，算进去会让同一副卦永远算不出同一个值，
// 去重与解读缓存也就失去意义。
//
// payload 里的数值、干支、宫位全部来自引擎，是同一输入下的确定产物，
// 因此同一副卦重复排盘（例如前端重放、服务端重试）会得到相同的指纹。
func SnapshotHash(chart schema.Chart) string {
	identity := struct {
		Method        schema.Method     `json:"method"`
		EngineVersion string            `json:"engine_version"`
		School        map[string]string `json:"school,omitempty"`
		Payload       any               `json:"payload"`
	}{
		Method:        chart.Method,
		EngineVersion: chart.EngineVersion,
		School:        chart.School,
		Payload:       chart.Payload,
	}
	raw, err := json.Marshal(identity)
	if err != nil {
		// 盘面 payload 都是可序列化的引擎结构，走到这里说明数据本身坏了。
		// 返回空串让调用方退化成「不缓存、不去重」，不影响正常解读。
		return ""
	}

	// 关键一步：先解回 any 再重新序列化，把「结构体字段顺序」归一成
	// 「键名升序」。同一个 payload 在排盘时是强类型结构体（按字段声明顺序
	// 输出），从库里读回来是 map[string]any（按键名排序输出），不归一的话
	// 两边的字节不同、指纹也就不同，缓存永远命中不了。
	var canonical any
	if err := json.Unmarshal(raw, &canonical); err != nil {
		return ""
	}
	raw, err = json.Marshal(canonical)
	if err != nil {
		return ""
	}

	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
