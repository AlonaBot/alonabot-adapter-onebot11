package outbound

import (
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
	"github.com/AlonaBot/alonabot-adapter-onebot11/message"
)

// ExtensionBindings 使用实际平台编解码与纯发送声明登记扩展。
func ExtensionBindings() []msg.Registration {
	return append([]msg.Registration{
		message.ForwardRefDef.Directions(false, true),
		message.AtAllDef.Directions(true, true),
		protocol.FaceCodecBinding,
	}, message.RawRegistrations()...)
}
