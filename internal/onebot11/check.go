package onebot11

import (
	"context"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/outbound"
)

// CheckMessage 通过纯发送计划预检格式和组合；资源引用内容待平台查询，返回 unknown。
func (i *instance) CheckMessage(ctx context.Context, to string, chain msg.Chain) (msg.SupportStatus, *errcode.Error) {
	return outbound.CheckMessage(ctx, i.id, to, chain)
}
