package onebot11

import (
	"context"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/outbound"
)

// sender 将实例持有的连接和平台能力绑定到出站流程。
func (i *instance) sender() outbound.Sender {
	return outbound.Sender{InstanceID: i.id, Call: i.call, Account: i.Account, MediaFile: i.mediaFile, ReadNodes: i.ReadNodes}
}

// SendChain 将整链交给平台发送计划，保留原始片段下标与全部物理回执。
func (i *instance) SendChain(ctx context.Context, to string, chain msg.Chain) (*msg.SendResult, *errcode.Error) {
	return i.Send(ctx, to, chain)
}

// SendText 发送纯文本，沿用整链校验与物理回执。
func (i *instance) SendText(ctx context.Context, to string, segment msg.TextSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// SendMention 发送独立提及，沿用整链校验与物理回执。
func (i *instance) SendMention(ctx context.Context, to string, segment msg.MentionSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// SendImage 发送图片及其说明，沿用媒体取件和回收流程。
func (i *instance) SendImage(ctx context.Context, to string, segment msg.ImageSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// SendVideo 发送视频及其说明，保留独立物理操作的回执。
func (i *instance) SendVideo(ctx context.Context, to string, segment msg.VideoSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// SendVoice 发送语音及其说明，保留独立物理操作的回执。
func (i *instance) SendVoice(ctx context.Context, to string, segment msg.VoiceSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// SendFile 上传文件，保留平台已接收但未提供消息 ID 的回执。
func (i *instance) SendFile(ctx context.Context, to string, segment msg.FileSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// SendForward 发送递归转发节点，保留子资源上传与父消息的物理回执。
func (i *instance) SendForward(ctx context.Context, to string, segment msg.ForwardSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// Send 转交整链并返回出站回执。
func (i *instance) Send(ctx context.Context, to string, chain msg.Chain) (*msg.SendResult, *errcode.Error) {
	return i.sender().Send(ctx, to, chain)
}

// Delete 转交待撤回消息 ID 并返回逐项回执。
func (i *instance) Delete(ctx context.Context, to string, ids []string) (*msg.DeleteResult, *errcode.Error) {
	return i.sender().Delete(ctx, to, ids)
}
