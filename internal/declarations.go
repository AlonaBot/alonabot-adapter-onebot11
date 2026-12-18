package onebot11

import (
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
	"github.com/AlonaBot/alonabot-adapter-onebot11/segment"
)

// extensionBindings 使用实际平台编解码与纯发送声明登记扩展。
func extensionBindings() []msg.Registration {
	return append([]msg.Registration{
		segment.ForwardRefDef.Directions(false, true),
		segment.AtAllDef.Directions(true, true),
		protocol.FaceCodecBinding,
	}, segment.RawRegistrations()...)
}
