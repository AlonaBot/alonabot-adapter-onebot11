// Package actions 集中注册 OneBot 11 公开的类型化动作。
package actions

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/poke"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/reaction"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
)

// Runtime 提供注册器从实例取得身份和平台调用能力的入口。
type Runtime[I adapter.Instance] struct {
	InstanceID func(I) string
	AccountID  func(I) string
	Call       func(I, context.Context, string, any, any) error   // 普通动作接受异步回执。
	Sync       func(I) (dispatch.SynchronousCall, *errcode.Error) // 表情动作多次调用使用同一连接。
}

// Register 只绑定共享定义与平台目标策略，参数和返回类型均从定义推导。
func Register[I adapter.Instance](r *adapter.Registry[I], runtime Runtime[I]) {
	r.Actions(
		chat(runtime, dispatch.GroupFile, client.GetGroupFileURLDef),
		chat(runtime, dispatch.PrivateFile, client.GetPrivateFileURLDef),
		chat(runtime, dispatch.Group, client.SetGroupBanDef),
		chat(runtime, dispatch.Group, client.SetGroupWholeBanDef),
		chat(runtime, dispatch.Group, client.SetGroupKickDef),
		chat(runtime, dispatch.Group, client.SetGroupCardDef),
		chat(runtime, dispatch.Group, client.SetGroupSpecialTitleDef),
		chat(runtime, dispatch.Group, client.SetGroupAdminDef),
		chat(runtime, dispatch.Group, client.SetGroupNameDef),
		chat(runtime, dispatch.Group, client.SetGroupLeaveDef),
		chat(runtime, dispatch.Group, client.GetGroupInfoDef),
		chat(runtime, dispatch.Group, client.GetGroupMemberInfoDef),
		chat(runtime, dispatch.Group, client.GetGroupMemberListDef),
		chat(runtime, dispatch.Chat, client.GetMessageDef),
		chat(runtime, dispatch.Chat, client.GetForwardMessageDef),
		chat(runtime, poke.Route, client.PokeDef),
		account(runtime, client.SetFriendAddRequestDef),
		account(runtime, client.SetGroupAddRequestDef),
		account(runtime, client.GetStrangerInfoDef),
		account(runtime, client.GetFriendListDef),
		account(runtime, client.GetGroupListDef),
		account(runtime, client.SendLikeDef),
		client.AddReactionDef.HandleResult(runtime.addReaction),
	)
}

// chat 由会话动作的可信目标提供 SID，不从插件参数推断群号。
func chat[I adapter.Instance, P, R any](runtime Runtime[I], policy dispatch.Policy, def action.ChatDefinition[P, R]) adapter.ActionBinding[I] {
	return def.HandleResult(func(i I, ctx context.Context, target adapter.ChatTarget, p P) (*action.Result[R], error) {
		return execute[R](runtime, i, ctx, target.SID, def.LocalName(), p, policy)
	})
}

// account 保留账号操作不依赖会话的签名。
func account[I adapter.Instance, P, R any](runtime Runtime[I], def action.AccountDefinition[P, R]) adapter.ActionBinding[I] {
	return def.HandleResult(func(i I, ctx context.Context, p P) (*action.Result[R], error) {
		return execute[R](runtime, i, ctx, "", def.LocalName(), p, dispatch.Account)
	})
}

// execute 沿用目标策略和连接选择，保留调用出错时随附的结果。
func execute[R any, I adapter.Instance](runtime Runtime[I], i I, ctx context.Context, to, name string, params any, policy dispatch.Policy) (*action.Result[R], error) {
	call := func(ctx context.Context, endpoint string, args, out any) error {
		return runtime.Call(i, ctx, endpoint, args, out)
	}
	raw, failure := dispatch.Execute(ctx, runtime.InstanceID(i), to, name, params, call, policy)
	return response[R](raw, failure)
}

// addReaction 在同一连接核验消息归属与执行表情操作。
func (r Runtime[I]) addReaction(i I, ctx context.Context, target adapter.ChatTarget, p client.AddReactionParams) (*action.Result[*client.Receipt], error) {
	raw, failure := reaction.Handle(ctx, r.InstanceID(i), r.AccountID(i), target.SID, p, func() (dispatch.SynchronousCall, *errcode.Error) { return r.Sync(i) })
	return response[*client.Receipt](raw, failure)
}

// response 区分没有响应体、有效的 JSON null 和带原始数据的失败。
func response[R any](raw json.RawMessage, failure *errcode.Error) (*action.Result[R], error) {
	var result *action.Result[R]
	if len(raw) > 0 {
		result = &action.Result[R]{Raw: raw}
	}
	if failure != nil {
		return result, failure
	}
	return result, nil
}
