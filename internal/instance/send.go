package instance

import (
	"context"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/outbound"
)

// sender 将实例持有的连接和平台能力绑定到出站流程。
func (i *instance) sender() outbound.Sender {
	return outbound.Sender{
		InstanceID: i.id, Call: i.call, Account: i.Account, ReadNodes: i.ReadNodes,
		Core: i.core, MediaDir: i.config.MediaDir, MediaURLBase: i.config.MediaURLBase, InlineMedia: &i.media,
	}
}

// SendPlan 描述按 OneBot 动作拆分的物理发送计划。
func (i *instance) SendPlan(_ context.Context, to string, chain msg.Chain) ([]adapter.SendOperation, *errcode.Error) {
	return i.sender().SendPlan(to, chain)
}

// SendChain 使用与 SDK 相同的计划执行器直接发送消息链。
func (i *instance) SendChain(ctx context.Context, to string, chain msg.Chain) (*msg.SendResult, *errcode.Error) {
	operations, safe := i.SendPlan(ctx, to, chain)
	if safe != nil {
		return nil, safe
	}
	return adapter.ExecuteSendPlan(ctx, to, len(chain), operations)
}

// Delete 转交待撤回消息 ID 并返回逐项回执。
func (i *instance) Delete(ctx context.Context, to string, ids []string) (*msg.DeleteResult, *errcode.Error) {
	return i.sender().Delete(ctx, to, ids)
}
