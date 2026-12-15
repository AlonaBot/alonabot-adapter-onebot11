package poke

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// Handle 向当前私聊对象或群聊中指定的用户发送戳一戳，保留平台回执及错误。
func Handle(ctx context.Context, instanceID, to string, params client.PokeParams, call dispatch.Call) (json.RawMessage, *errcode.Error) {
	return dispatch.Execute(ctx, instanceID, to, "poke", params, call, route)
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
