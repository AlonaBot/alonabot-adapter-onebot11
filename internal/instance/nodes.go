package instance

import (
	"context"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/inbound/forward"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// ReadNodes 查询转发资源或消息引用；节点失败后继续读取其余节点，可读内容与错误一起返回。
func (i *instance) ReadNodes(ctx context.Context, to string, segment msg.ForwardSegment) ([]msg.ForwardItem, *errcode.Error) {
	reader := forward.Reader{InstanceID: i.id, AccountID: i.account.ID, Call: i.callForMessages}
	items, err := reader.Read(ctx, to, segment)
	return items, protocol.MapError(err)
}
