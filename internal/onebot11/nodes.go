package onebot11

import (
	"context"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/nodes"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/protocol"
)

// ReadNodes 查询转发资源或消息引用；节点失败后继续读取其余节点，可读内容与错误一起返回。
func (i *instance) ReadNodes(ctx context.Context, to string, forward msg.ForwardSegment) ([]msg.ForwardItem, *errcode.Error) {
	reader := nodes.Reader{InstanceID: i.id, AccountID: i.account.ID, Call: i.call}
	items, err := reader.Read(ctx, to, forward)
	return items, protocol.PublicError(err)
}
