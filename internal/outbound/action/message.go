package action

import (
	"context"

	sdkaction "github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// getMessage 仅在同步回执与请求消息及当前会话匹配时交付原文。
func (r Runtime[I]) getMessage(i I, ctx context.Context, target adapter.ChatTarget, p obaction.GetMessageParams) (*sdkaction.Result[obaction.Message], error) {
	// 1. 会话由 Core 提供，平台只接收消息 ID。
	if _, err := protocol.TargetParams(r.InstanceID(i), target.SID); err != nil {
		return nil, protocol.MapError(err)
	}
	id, failure := parseMessageID(p.MessageID)
	if failure != nil {
		return nil, failure
	}

	// 2. 查询失败或无法确认归属时，不向调用方返回平台数据。
	var result client.SynchronousData
	if err := r.Call(i, ctx, obaction.GetMessageDef.LocalName(), map[string]int64{"message_id": id}, &result); err != nil {
		return nil, protocol.MapError(err)
	}
	if err := protocol.VerifyMessageTarget(result.Raw, p.MessageID, target.SID, r.AccountID(i)); err != nil {
		return nil, errcode.Unavailable.New("cannot verify onebot message target")
	}
	return &sdkaction.Result[obaction.Message]{Raw: result.Raw}, nil
}
