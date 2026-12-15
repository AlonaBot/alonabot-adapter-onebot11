// Package actions 集中注册 OneBot 11 公开的类型化动作。
package actions

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/forwardmessage"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/friendlist"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/friendrequest"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/groupadmin"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/groupfileurl"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/groupinfo"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/groupleave"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/grouplist"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/groupmute"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/groupname"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/grouprequest"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/like"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/membercard"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/memberinfo"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/memberkick"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/memberlist"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/membermute"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/membertitle"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/messageinfo"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/poke"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/privatefileurl"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/reaction"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/strangerinfo"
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

	register[map[string]any](registry, runtime, "get_group_file_url", action.ScopeChat, groupfileurl.Handle)
	register[map[string]any](registry, runtime, "get_private_file_url", action.ScopeChat, privatefileurl.Handle)
	register[map[string]any](registry, runtime, "set_group_ban", action.ScopeChat, membermute.Handle)
	register[map[string]any](registry, runtime, "set_group_whole_ban", action.ScopeChat, groupmute.Handle)
	register[map[string]any](registry, runtime, "set_group_kick", action.ScopeChat, memberkick.Handle)
	register[map[string]any](registry, runtime, "set_group_card", action.ScopeChat, membercard.Handle)
	register[map[string]any](registry, runtime, "set_group_special_title", action.ScopeChat, membertitle.Handle)
	register[map[string]any](registry, runtime, "set_group_admin", action.ScopeChat, groupadmin.Handle)
	register[map[string]any](registry, runtime, "set_group_name", action.ScopeChat, groupname.Handle)
	register[map[string]any](registry, runtime, "set_group_leave", action.ScopeChat, groupleave.Handle)
	register[map[string]any](registry, runtime, "get_group_info", action.ScopeChat, groupinfo.Handle)
	register[map[string]any](registry, runtime, "get_group_member_info", action.ScopeChat, memberinfo.Handle)
	register[[]map[string]any](registry, runtime, "get_group_member_list", action.ScopeChat, memberlist.Handle)
	register[map[string]any](registry, runtime, "get_msg", action.ScopeChat, messageinfo.Handle)
	register[map[string]any](registry, runtime, "get_forward_msg", action.ScopeChat, forwardmessage.Handle)
	register[map[string]any](registry, runtime, "poke", action.ScopeChat, poke.Handle)
	register[map[string]any](registry, runtime, "set_friend_add_request", action.ScopeAccount, friendrequest.Handle)
	register[map[string]any](registry, runtime, "set_group_add_request", action.ScopeAccount, grouprequest.Handle)
	register[map[string]any](registry, runtime, "get_stranger_info", action.ScopeAccount, strangerinfo.Handle)
	register[[]map[string]any](registry, runtime, "get_friend_list", action.ScopeAccount, friendlist.Handle)
	register[[]map[string]any](registry, runtime, "get_group_list", action.ScopeAccount, grouplist.Handle)
	register[map[string]any](registry, runtime, "send_like", action.ScopeAccount, like.Handle)
}

// register 在 SDK 注册声明处把实例调用能力传给单个处理函数。
func register[R, P any, I adapter.Instance](
	registry *adapter.Registry[I],
	runtime Runtime[I],
	name string,
	scope action.Scope,
	handle func(context.Context, string, string, P, dispatch.Call) (json.RawMessage, *errcode.Error),
) {
	definition := action.Action[P, R](protocol.AdapterID+"."+name, actionVersion, scope)
	registry.Actions(adapter.HandleAction(definition, func(i I, ctx context.Context, to string, params P) (*adapter.ActionResult[R], *errcode.Error) {
		raw, failure := handle(ctx, runtime.InstanceID(i), to, params, func(ctx context.Context, endpoint string, args, out any) error {
			return runtime.Call(i, ctx, endpoint, args, out)
		})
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
