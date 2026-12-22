package outbound

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
)

//go:embed declarations/formats.json
var formatDeclarationsJSON []byte

//go:embed declarations/combinations.json
var combinationDeclarationsJSON []byte

// RegisterFormats 在非 nil registry 中添加附件来源与引用格式策略；其他声明保留原值。
// 固定资源解码失败时 panic，尚未写入格式策略。
func RegisterFormats[I adapter.Instance](registry *adapter.Registry[I]) {
	// 1. 完整解析内置策略，解析失败时注册表保持原值。
	var policies map[string]adapter.FormatPolicy
	if err := json.Unmarshal(formatDeclarationsJSON, &policies); err != nil {
		panic(fmt.Errorf("decode declarations/formats.json: %w", err))
	}

	// 2. 按标准格式顺序写入显式策略，仅声明平台实际支持的格式。
	for _, format := range msg.StandardFormats() {
		if policy, ok := policies[format.Name]; ok {
			registry.Support(msg.FormatKey{Name: format.Name, Version: format.Version}, policy)
		}
	}
}

// CombinationRules 解码平台组合约束与示例，固定资源损坏时报告路径和原始错误。
func CombinationRules() []msg.CombinationRule {
	var rules []msg.CombinationRule
	if err := json.Unmarshal(combinationDeclarationsJSON, &rules); err != nil {
		panic(fmt.Errorf("decode declarations/combinations.json: %w", err))
	}
	return rules
}
