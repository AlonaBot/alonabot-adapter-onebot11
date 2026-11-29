package onebot11

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/segment"
)

//go:embed declarations/capabilities.json
var capabilityDeclarationsJSON []byte

//go:embed declarations/extensions.json
var extensionDescriptionsJSON []byte

// platformCapabilities 每次解码固定资源，返回可独立修改的能力列表；资源损坏时保留路径和原始错误。
func platformCapabilities() []msg.Capability {
	var capabilities []msg.Capability
	if err := json.Unmarshal(capabilityDeclarationsJSON, &capabilities); err != nil {
		panic(fmt.Errorf("decode declarations/capabilities.json: %w", err))
	}
	return capabilities
}

// extensionDeclarations 保留 Go 中的类型绑定与注册顺序，说明和载荷例子来自固定资源。
func extensionDeclarations() []adapter.ExtensionDeclaration {
	var descriptions map[string]struct {
		Description string          `json:"description"`
		ExampleJSON json.RawMessage `json:"example_json"`
	}
	if err := json.Unmarshal(extensionDescriptionsJSON, &descriptions); err != nil {
		panic(fmt.Errorf("decode declarations/extensions.json: %w", err))
	}
	forward, atAll, face := descriptions["forward_ref"], descriptions["at_all"], descriptions["face"]
	out := []adapter.ExtensionDeclaration{
		adapter.Extension[segment.ForwardReference]("onebot11.forward_ref", 1).Describe(forward.Description, forward.ExampleJSON),
		adapter.Extension[segment.Empty]("onebot11.at_all", 1).Describe(atAll.Description, atAll.ExampleJSON),
		adapter.Extension[segment.Face]("onebot11.face", 1).Describe(face.Description, face.ExampleJSON),
	}
	for _, name := range []string{"json", "xml", "music", "share", "location", "rps", "dice", "shake", "contact", "markdown", "segment"} {
		description := descriptions[name]
		out = append(out, adapter.Extension[segment.Raw]("onebot11."+name, 1).Describe(description.Description, description.ExampleJSON))
	}
	return out
}
