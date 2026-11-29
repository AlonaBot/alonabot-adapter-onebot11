package onebot11

import (
	"context"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
)

const (
	plainTextRule   = "onebot11.plain_text"
	mediaRule       = "onebot11.media"
	forwardRule     = "onebot11.forward_nodes"
	replyRule       = "onebot11.reply_first"
	extensionRule   = "onebot11.extensions"
	unsupportedRule = "onebot11.unsupported_formats"
)

// CheckMessage 通过纯发送计划预检格式和组合；资源引用内容待平台查询，返回 unknown。
func (i *instance) CheckMessage(ctx context.Context, to string, chain msg.Chain) (msg.SupportStatus, *errcode.Error) {
	if err := ctx.Err(); err != nil {
		return msg.SupportUnknown, safePublic(err)
	}
	if _, err := i.plan(to, chain); err != nil {
		return msg.SupportUnsupported, safePublic(err)
	}
	if hasForwardReference(chain) {
		return msg.SupportUnknown, nil
	}
	return msg.SupportSupported, nil
}

func hasForwardReference(chain msg.Chain) bool {
	for _, segment := range chain {
		switch value := segment.(type) {
		case msg.ExtensionSegment:
			if value.Name == "onebot11.forward_ref" {
				return true
			}
		case msg.ForwardSegment:
			for _, item := range value.Items {
				if hasForwardReference(item.Chain) {
					return true
				}
			}
		}
	}
	return false
}
