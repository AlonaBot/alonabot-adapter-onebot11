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
	registerReaction(registry, runtime)

	targetFor := func(scope action.Scope, policy dispatch.Policy) actionTarget[I] {
		return actionTarget[I]{registry: registry, runtime: runtime, scope: scope, policy: policy}
	}
	groupFile := targetFor(action.ScopeChat, dispatch.GroupFile)
	privateFile := targetFor(action.ScopeChat, dispatch.PrivateFile)
	group := targetFor(action.ScopeChat, dispatch.Group)
	chat := targetFor(action.ScopeChat, dispatch.Chat)
	pokeTarget := targetFor(action.ScopeChat, poke.Route)
	account := targetFor(action.ScopeAccount, dispatch.Account)

	bindObject[client.GetGroupFileURLParams](groupFile, "get_group_file_url")
	bindObject[client.GetPrivateFileURLParams](privateFile, "get_private_file_url")

	bindObject[client.SetGroupBanParams](group, "set_group_ban")
	bindObject[client.SetGroupWholeBanParams](group, "set_group_whole_ban")
	bindObject[client.SetGroupKickParams](group, "set_group_kick")
	bindObject[client.SetGroupCardParams](group, "set_group_card")
	bindObject[client.SetGroupSpecialTitleParams](group, "set_group_special_title")
	bindObject[client.SetGroupAdminParams](group, "set_group_admin")
	bindObject[client.SetGroupNameParams](group, "set_group_name")
	bindObject[client.SetGroupLeaveParams](group, "set_group_leave")
	bindObject[client.GetGroupInfoParams](group, "get_group_info")
	bindObject[client.GetGroupMemberInfoParams](group, "get_group_member_info")
	bindArray[client.GetGroupMemberListParams](group, "get_group_member_list")

	bindObject[client.GetMessageParams](chat, "get_msg")
	bindObject[client.GetForwardMessageParams](chat, "get_forward_msg")
	bindObject[client.PokeParams](pokeTarget, "poke")

	bindObject[client.SetFriendAddRequestParams](account, "set_friend_add_request")
	bindObject[client.SetGroupAddRequestParams](account, "set_group_add_request")
	bindObject[client.GetStrangerInfoParams](account, "get_stranger_info")
	bindArray[client.GetFriendListParams](account, "get_friend_list")
	bindArray[client.GetGroupListParams](account, "get_group_list")
	bindObject[client.SendLikeParams](account, "send_like")
}

// actionTarget 绑定注册表、实例调用能力和一组动作共用的目标规则。
type actionTarget[I adapter.Instance] struct {
	registry *adapter.Registry[I]
	runtime  Runtime[I]
	scope    action.Scope
	policy   dispatch.Policy
}

// bindObject 注册返回 JSON 对象的动作。
func bindObject[P any, I adapter.Instance](target actionTarget[I], name string) {
	bind[P, map[string]any](target, name)
}

// bindArray 注册返回 JSON 对象数组的动作。
func bindArray[P any, I adapter.Instance](target actionTarget[I], name string) {
	bind[P, []map[string]any](target, name)
}

// bind 把 SDK 动作绑定到共享调度；目标策略可按可信会话调整平台动作名和参数。
func bind[P, R any, I adapter.Instance](target actionTarget[I], name string) {
	runtime := target.runtime
	definition := action.Action[P, R](protocol.AdapterID+"."+name, actionVersion, target.scope)
	target.registry.Actions(adapter.HandleAction(definition, func(i I, ctx context.Context, to string, params P) (*adapter.ActionResult[R], *errcode.Error) {
		call := func(ctx context.Context, endpoint string, args, out any) error {
			return runtime.Call(i, ctx, endpoint, args, out)
		}
		raw, failure := dispatch.Execute(ctx, runtime.InstanceID(i), to, name, params, call, target.policy)
		return rawResult[R](raw), failure
	}))
}

// registerReaction 单独注册表情动作，保留它使用的固定连接调用。
func registerReaction[I adapter.Instance](registry *adapter.Registry[I], runtime Runtime[I]) {
	reactionDefinition := action.Action[client.AddReactionParams, map[string]any](protocol.AdapterID+"."+client.AddReactionAction, actionVersion, action.ScopeChat)
	registry.Actions(adapter.HandleAction(reactionDefinition, func(i I, ctx context.Context, to string, params client.AddReactionParams) (*adapter.ActionResult[map[string]any], *errcode.Error) {
		raw, failure := reaction.Handle(ctx, runtime.InstanceID(i), runtime.AccountID(i), to, params, func() (dispatch.SynchronousCall, *errcode.Error) { return runtime.Sync(i) })
		return rawResult[map[string]any](raw), failure
	}))
}

// rawResult 不为没有平台回执的动作生成空的 SDK 结果。
func rawResult[R any](raw json.RawMessage) *adapter.ActionResult[R] {
	if len(raw) == 0 {
		return nil
	}
	return &adapter.ActionResult[R]{Raw: raw}
}
