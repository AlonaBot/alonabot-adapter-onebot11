// Package poke 按会话目标选择 OneBot 11 的戳一戳接口。
package poke

import (
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// Route 按可信会话选择群聊或私聊平台接口，并设置对应的目标参数。
func Route(instanceID, to, _ string, params map[string]any) (string, *errcode.Error) {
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
