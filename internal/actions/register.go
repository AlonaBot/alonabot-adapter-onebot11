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
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// actionVersion 标识此处登记的 SDK 动作版本。
const actionVersion = 1

// Runtime 提供注册器从实例取得身份和平台调用能力的入口。
type Runtime[I adapter.Instance] struct {
	InstanceID func(I) string
	AccountID  func(I) string
	Call       func(I, context.Context, string, any, any) error   // 普通动作接受异步回执。
	Sync       func(I) (dispatch.SynchronousCall, *errcode.Error) // 表情动作多次调用使用同一连接。
}

// Register 按声明顺序将类型化动作写入 registry，连接由 runtime 提供。
func Register[I adapter.Instance](registry *adapter.Registry[I], runtime Runtime[I]) {
	reactionDefinition := action.Action[client.AddReactionParams, map[string]any](protocol.AdapterID+"."+client.AddReactionAction, actionVersion, action.ScopeChat)
	registry.Actions(adapter.HandleAction(reactionDefinition, func(i I, ctx context.Context, to string, params client.AddReactionParams) (*adapter.ActionResult[map[string]any], *errcode.Error) {
		raw, failure := reaction.Handle(ctx, runtime.InstanceID(i), runtime.AccountID(i), to, params, func() (dispatch.SynchronousCall, *errcode.Error) { return runtime.Sync(i) })
		return rawResult[map[string]any](raw), failure
	}))

	register[client.GetGroupFileURLParams, map[string]any](registry, runtime, "get_group_file_url", action.ScopeChat, dispatch.GroupFile)
	register[client.GetPrivateFileURLParams, map[string]any](registry, runtime, "get_private_file_url", action.ScopeChat, dispatch.PrivateFile)
	register[client.SetGroupBanParams, map[string]any](registry, runtime, "set_group_ban", action.ScopeChat, dispatch.Group)
	register[client.SetGroupWholeBanParams, map[string]any](registry, runtime, "set_group_whole_ban", action.ScopeChat, dispatch.Group)
	register[client.SetGroupKickParams, map[string]any](registry, runtime, "set_group_kick", action.ScopeChat, dispatch.Group)
	register[client.SetGroupCardParams, map[string]any](registry, runtime, "set_group_card", action.ScopeChat, dispatch.Group)
	register[client.SetGroupSpecialTitleParams, map[string]any](registry, runtime, "set_group_special_title", action.ScopeChat, dispatch.Group)
	register[client.SetGroupAdminParams, map[string]any](registry, runtime, "set_group_admin", action.ScopeChat, dispatch.Group)
	register[client.SetGroupNameParams, map[string]any](registry, runtime, "set_group_name", action.ScopeChat, dispatch.Group)
	register[client.SetGroupLeaveParams, map[string]any](registry, runtime, "set_group_leave", action.ScopeChat, dispatch.Group)
	register[client.GetGroupInfoParams, map[string]any](registry, runtime, "get_group_info", action.ScopeChat, dispatch.Group)
	register[client.GetGroupMemberInfoParams, map[string]any](registry, runtime, "get_group_member_info", action.ScopeChat, dispatch.Group)
	register[client.GetGroupMemberListParams, []map[string]any](registry, runtime, "get_group_member_list", action.ScopeChat, dispatch.Group)
	register[client.GetMessageParams, map[string]any](registry, runtime, "get_msg", action.ScopeChat, dispatch.Chat)
	register[client.GetForwardMessageParams, map[string]any](registry, runtime, "get_forward_msg", action.ScopeChat, dispatch.Chat)
	register[client.PokeParams, map[string]any](registry, runtime, "poke", action.ScopeChat, poke.Route)
	register[client.SetFriendAddRequestParams, map[string]any](registry, runtime, "set_friend_add_request", action.ScopeAccount, dispatch.Account)
	register[client.SetGroupAddRequestParams, map[string]any](registry, runtime, "set_group_add_request", action.ScopeAccount, dispatch.Account)
	register[client.GetStrangerInfoParams, map[string]any](registry, runtime, "get_stranger_info", action.ScopeAccount, dispatch.Account)
	register[client.GetFriendListParams, []map[string]any](registry, runtime, "get_friend_list", action.ScopeAccount, dispatch.Account)
	register[client.GetGroupListParams, []map[string]any](registry, runtime, "get_group_list", action.ScopeAccount, dispatch.Account)
	register[client.SendLikeParams, map[string]any](registry, runtime, "send_like", action.ScopeAccount, dispatch.Account)
}

// register 把 SDK 动作绑定到共享调度；目标策略可按可信会话调整平台动作名和参数。
func register[P, R any, I adapter.Instance](
	registry *adapter.Registry[I],
	runtime Runtime[I],
	name string,
	scope action.Scope,
	policy dispatch.Policy,
) {
	definition := action.Action[P, R](protocol.AdapterID+"."+name, actionVersion, scope)
	registry.Actions(adapter.HandleAction(definition, func(i I, ctx context.Context, to string, params P) (*adapter.ActionResult[R], *errcode.Error) {
		call := func(ctx context.Context, endpoint string, args, out any) error {
			return runtime.Call(i, ctx, endpoint, args, out)
		}
		raw, failure := dispatch.Execute(ctx, runtime.InstanceID(i), to, name, params, call, policy)
		return rawResult[R](raw), failure
	}))
}

// rawResult 不为没有平台回执的动作生成空的 SDK 结果。
func rawResult[R any](raw json.RawMessage) *adapter.ActionResult[R] {
	if len(raw) == 0 {
		return nil
	}
	return &adapter.ActionResult[R]{Raw: raw}
}
