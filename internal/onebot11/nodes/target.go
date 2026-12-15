package nodes

import (
	"encoding/json"
	"fmt"

	msg "github.com/AlonaBot/AlonaBot/sdk/message"
)

// verifyMessageTarget 在读取正文和媒体前核对平台返回的原消息归属。
func (r Reader) verifyMessageTarget(raw json.RawMessage, id, to string) error {
	// 1. 核对请求 ID，避免将其他消息的正文当作本次查询结果。
	var location struct {
		MessageID   json.Number `json:"message_id"`
		MessageType string      `json:"message_type"`
		GroupID     json.Number `json:"group_id"`
		TargetID    json.Number `json:"target_id"` // 机器人发出的私聊消息需提供收件人 ID。
		Sender      struct {
			UserID json.Number `json:"user_id"`
		} `json:"sender"`
	}
	if err := json.Unmarshal(raw, &location); err != nil {
		return fmt.Errorf("decode get_msg location: %w", err)
	}
	if location.MessageID == "" || string(location.MessageID) != id {
		return fmt.Errorf("get_msg message_id %q does not match requested %q", location.MessageID, id)
	}

	// 2. ReadNodes 已校验 to；递归查询沿用该会话，群消息还需群号匹配。
	_, chatType, chatID, _, _ := msg.ParseSID(to)
	kind := "private"
	if chatType == msg.ChatGroup {
		kind = "group"
	}
	if location.MessageType != kind {
		return fmt.Errorf("get_msg message_type %q does not match current %q", location.MessageType, kind)
	}
	if chatType == msg.ChatGroup {
		if location.GroupID == "" || string(location.GroupID) != chatID {
			return fmt.Errorf("get_msg group_id %q does not match current group %q", location.GroupID, chatID)
		}
		return nil
	}

	// 3. 私聊以发送者识别对端；机器人发出的消息改用收件人，字段缺失也会报错。
	peer := location.Sender.UserID
	if string(peer) == r.AccountID {
		peer = location.TargetID
	}
	if peer == "" || string(peer) != chatID {
		return fmt.Errorf("get_msg private peer %q does not match current peer %q", peer, chatID)
	}
	return nil
}
