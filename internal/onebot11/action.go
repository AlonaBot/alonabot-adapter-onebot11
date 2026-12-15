package onebot11

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/protocol"
)

// actionBindings 将公开参数与作用域绑定到原始平台动作。
func actionBindings() []adapter.ActionBinding[*instance] {
	return []adapter.ActionBinding[*instance]{
		reactionBinding(),
		bindAction(action.Action[client.GetGroupFileURLParams, map[string]any]("onebot11.get_group_file_url", 1, action.ScopeChat)),
		bindAction(action.Action[client.GetPrivateFileURLParams, map[string]any]("onebot11.get_private_file_url", 1, action.ScopeChat)),
		bindAction(action.Action[client.SetGroupBanParams, map[string]any]("onebot11.set_group_ban", 1, action.ScopeChat)),
		bindAction(action.Action[client.SetGroupWholeBanParams, map[string]any]("onebot11.set_group_whole_ban", 1, action.ScopeChat)),
		bindAction(action.Action[client.SetGroupKickParams, map[string]any]("onebot11.set_group_kick", 1, action.ScopeChat)),
		bindAction(action.Action[client.SetGroupCardParams, map[string]any]("onebot11.set_group_card", 1, action.ScopeChat)),
		bindAction(action.Action[client.SetGroupSpecialTitleParams, map[string]any]("onebot11.set_group_special_title", 1, action.ScopeChat)),
		bindAction(action.Action[client.SetGroupAdminParams, map[string]any]("onebot11.set_group_admin", 1, action.ScopeChat)),
		bindAction(action.Action[client.SetGroupNameParams, map[string]any]("onebot11.set_group_name", 1, action.ScopeChat)),
		bindAction(action.Action[client.SetGroupLeaveParams, map[string]any]("onebot11.set_group_leave", 1, action.ScopeChat)),
		bindAction(action.Action[client.GetGroupInfoParams, map[string]any]("onebot11.get_group_info", 1, action.ScopeChat)),
		bindAction(action.Action[client.GetGroupMemberInfoParams, map[string]any]("onebot11.get_group_member_info", 1, action.ScopeChat)),
		bindAction(action.Action[client.GetGroupMemberListParams, []map[string]any]("onebot11.get_group_member_list", 1, action.ScopeChat)),
		bindAction(action.Action[client.GetMessageParams, map[string]any]("onebot11.get_msg", 1, action.ScopeChat)),
		bindAction(action.Action[client.GetForwardMessageParams, map[string]any]("onebot11.get_forward_msg", 1, action.ScopeChat)),
		bindAction(action.Action[client.PokeParams, map[string]any]("onebot11.poke", 1, action.ScopeChat)),
		bindAction(action.Action[client.SetFriendAddRequestParams, map[string]any]("onebot11.set_friend_add_request", 1, action.ScopeAccount)),
		bindAction(action.Action[client.SetGroupAddRequestParams, map[string]any]("onebot11.set_group_add_request", 1, action.ScopeAccount)),
		bindAction(action.Action[client.GetStrangerInfoParams, map[string]any]("onebot11.get_stranger_info", 1, action.ScopeAccount)),
		bindAction(action.Action[client.GetFriendListParams, []map[string]any]("onebot11.get_friend_list", 1, action.ScopeAccount)),
		bindAction(action.Action[client.GetGroupListParams, []map[string]any]("onebot11.get_group_list", 1, action.ScopeAccount)),
		bindAction(action.Action[client.SendLikeParams, map[string]any]("onebot11.send_like", 1, action.ScopeAccount)),
	}
}

// bindAction 将定义的参数编码为平台 JSON，并保留平台返回的原文与安全错误。
func bindAction[P, R any](definition action.Definition[P, R]) adapter.ActionBinding[*instance] {
	return adapter.HandleAction(definition, func(i *instance, ctx context.Context, to string, params P) (*adapter.ActionResult[R], *errcode.Error) {
		// 1. 编码通过定义校验的参数，失败时保留编码原因。
		raw, err := definition.EncodeParams(params)
		if err != nil {
			return nil, protocol.MapError(err)
		}

		// 2. 执行平台动作，原始结果与平台错误同时返回。
		result, failure := i.action(ctx, to, definition.Declaration().Name(), raw)
		if len(result) == 0 {
			return nil, failure
		}

		return &adapter.ActionResult[R]{Raw: result}, failure
	})
}

// action 执行注册的动作，覆盖会话目标并保留平台返回的数据与失败。
func (i *instance) action(ctx context.Context, to, name string, raw json.RawMessage) (json.RawMessage, *errcode.Error) {
	// 1. 解码经定义验证的参数，数字保留原文。
	var params map[string]any
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	if err := decoder.Decode(&params); err != nil {
		return nil, protocol.MapError(err)
	}

	// 2. 目标身份来自 Core；会话动作覆盖平台目标字段，账号动作要求空会话。
	actionName := strings.TrimPrefix(name, "onebot11.")
	switch name {
	case "onebot11.get_group_file_url", "onebot11.get_private_file_url":
		target, err := protocol.TargetParams(i.id, to)
		if err != nil {
			return nil, protocol.MapError(err)
		}
		kind := "group"
		key := "group_id"
		if actionName == "get_private_file_url" {
			kind = "private"
			key = "user_id"
		}
		if target["message_type"] != kind {
			return nil, errcode.InvalidArgument.New("file URL action requires matching session")
		}
		delete(params, "group_id")
		delete(params, "user_id")
		params[key] = target[key]
	case "onebot11.set_group_ban", "onebot11.set_group_whole_ban", "onebot11.set_group_kick",
		"onebot11.set_group_card", "onebot11.set_group_special_title", "onebot11.set_group_admin",
		"onebot11.set_group_name", "onebot11.set_group_leave", "onebot11.get_group_info",
		"onebot11.get_group_member_info", "onebot11.get_group_member_list":
		target, err := protocol.TargetParams(i.id, to)
		if err != nil {
			return nil, protocol.MapError(err)
		}
		if target["message_type"] != "group" {
			return nil, &errcode.Error{Code: errcode.Unsupported, Message: "action requires group target"}
		}
		params["group_id"] = target["group_id"]
	case "onebot11.get_msg", "onebot11.get_forward_msg":
		if _, err := protocol.TargetParams(i.id, to); err != nil {
			return nil, protocol.MapError(err)
		}
	case "onebot11.poke":
		target, err := protocol.TargetParams(i.id, to)
		if err != nil {
			return nil, protocol.MapError(err)
		}
		if target["message_type"] == "group" {
			actionName = "group_poke"
			params["group_id"] = target["group_id"]
		} else {
			actionName = "friend_poke"
			params["user_id"] = target["user_id"]
		}
	case "onebot11.set_friend_add_request", "onebot11.set_group_add_request", "onebot11.get_stranger_info",
		"onebot11.get_friend_list", "onebot11.get_group_list", "onebot11.send_like":
		if to != "" {
			return nil, &errcode.Error{Code: errcode.InvalidArgument, Message: "account action requires empty target"}
		}
	default:
		return nil, &errcode.Error{Code: errcode.Unsupported, Message: "undeclared onebot action"}
	}

	// 3. 执行原始 API 并保留 data 与平台错误，包括部分失败结果。
	var result json.RawMessage
	err := i.call(ctx, actionName, params, &result)
	return result, protocol.MapError(err)
}
