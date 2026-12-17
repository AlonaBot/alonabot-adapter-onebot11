package onebot11

import (
	_ "embed"
	"encoding/json"
	"fmt"

	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
	"github.com/AlonaBot/alonabot-adapter-onebot11/segment"
)

//go:embed declarations/capabilities.json
var capabilityDeclarationsJSON []byte

// platformCapabilities 每次解码固定资源，返回可独立修改的能力列表；资源损坏时保留路径和原始错误。
func platformCapabilities() []msg.Capability {
	var capabilities []msg.Capability
	if err := json.Unmarshal(capabilityDeclarationsJSON, &capabilities); err != nil {
		panic(fmt.Errorf("decode declarations/capabilities.json: %w", err))
	}
	return capabilities
}

// extensionBindings 使用实际平台编解码与纯发送声明登记扩展。
func extensionBindings() []msg.Registration {
	return append([]msg.Registration{
		segment.ForwardRefDef.Directions(false, true),
		segment.AtAllDef.Directions(true, true),
		protocol.FaceCodecBinding,
	}, segment.RawRegistrations()...)
}
