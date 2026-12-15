package poke

import (
	"github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/binding"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// Bind 注册 poke 的会话作用域、参数与返回类型。
func Bind[I adapter.Instance](runtime binding.Runtime[I]) adapter.ActionBinding[I] {
	return binding.Bind[client.PokeParams, map[string]any](runtime, "poke", action.ScopeChat, route)
}

// route 按群聊或私聊选择平台戳一戳接口，并设置对应会话目标。
func route(instanceID, to, _ string, params map[string]any) (string, *errcode.Error) {
	target, err := protocol.TargetParams(instanceID, to)
	if err != nil {
		return "", protocol.MapError(err)
	}
	if target["message_type"] == "group" {
		params["group_id"] = target["group_id"]
		return "group_poke", nil
	}
	params["user_id"] = target["user_id"]
	return "friend_poke", nil
}
