package onebot11

import (
	_ "embed"
	"encoding/json"
	"fmt"

	msg "github.com/AlonaBot/AlonaBot/sdk/message"
)

//go:embed declarations/formats.json
var formatDeclarationsJSON []byte

//go:embed declarations/combinations.json
var combinationDeclarationsJSON []byte

// messageFormats 每次解析平台覆盖项，复用 SDK 新建的标准 Schema 与例子。
func messageFormats() []msg.MessageFormat {
	var overrides map[string]msg.MessageFormat
	if err := json.Unmarshal(formatDeclarationsJSON, &overrides); err != nil {
		panic(fmt.Errorf("decode declarations/formats.json: %w", err))
	}
	formats := msg.StandardFormats()
	for n := range formats {
		format := &formats[n]
		format.Status = msg.SupportSupported
		if override, ok := overrides[format.Name]; ok {
			format.Status = override.Status
			format.Description = override.Description
			format.Sources = override.Sources
			if override.ExampleJSON != nil {
				format.ExampleJSON = override.ExampleJSON
			}
		}
	}
	return formats
}

func combinationRules() []msg.CombinationRule {
	var rules []msg.CombinationRule
	if err := json.Unmarshal(combinationDeclarationsJSON, &rules); err != nil {
		panic(fmt.Errorf("decode declarations/combinations.json: %w", err))
	}
	return rules
}
