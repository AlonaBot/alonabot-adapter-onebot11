package protocol

import (
	"encoding/json"
	"errors"
	"fmt"

	msg "github.com/AlonaBot/AlonaBot/sdk/message"
)

// VerifyMessageTarget 在读取正文和媒体前核对平台返回的原消息归属。
func VerifyMessageTarget(raw json.RawMessage, id, to, accountID string) error {
	// 1. 核对请求 ID，避免将其他消息的正文当作本次查询结果。
	var row map[string]json.RawMessage
	if err := json.Unmarshal(raw, &row); err != nil {
		return fmt.Errorf("decode get_msg location: %w", err)
	}
	var messageID json.Number
	if json.Unmarshal(row["message_id"], &messageID) != nil || messageID == "" || messageID.String() != id {
		return fmt.Errorf("get_msg message_id %q does not match requested %q", messageID, id)
	}

	// 2. 调用方已校验 to，群消息还需群号匹配。单条私聊查询不能借用历史页的收件人例外。
	_, chatType, chatID, _, _ := msg.ParseSID(to)
	if chatType == msg.ChatGroup {
		var group json.Number
		if string(row["message_type"]) != `"group"` || json.Unmarshal(row["group_id"], &group) != nil || group.String() != chatID {
			return errors.New("get_msg does not match current group")
		}
		return nil
	}
	return NormalizePrivateMessage(row, chatID, accountID)
}

// ErrMissingRecipient 表示自发私聊的三个账号字段均匹配登录账号，但没有收件人字段。
var ErrMissingRecipient = errors.New("missing private recipient")

// NormalizePrivateMessage 核对私聊双方，将字符串发送者编号规范为公开结果要求的整数。
func NormalizePrivateMessage(row map[string]json.RawMessage, peer, account string) error {
	// 1. 群临时会话仍为私聊，群号只标识来源，不是会话对端。
	if string(row["message_type"]) != `"private"` {
		return errors.New("not a private message")
	}
	if group := row["group_id"]; group != nil && string(group) != "null" {
		var id json.Number
		if string(row["sub_type"]) != `"group"` || string(row["temp_source"]) != "0" || json.Unmarshal(group, &id) != nil {
			return errors.New("invalid private message source")
		}
		if n, err := id.Int64(); err != nil || n <= 0 {
			return errors.New("invalid temporary group ID")
		}
	}

	// 2. 发送者必须明确；其余身份字段可省略，但提供时须相互一致。
	var sender map[string]json.RawMessage
	var from json.Number
	if json.Unmarshal(row["sender"], &sender) != nil || json.Unmarshal(sender["user_id"], &from) != nil || from == "" {
		return errors.New("invalid private sender")
	}
	var user, recipient, self json.Number
	if value, ok := row["user_id"]; ok && (json.Unmarshal(value, &user) != nil || user != from) {
		return errors.New("inconsistent private sender")
	}
	if value, ok := row["target_id"]; ok && (json.Unmarshal(value, &recipient) != nil || recipient == "") {
		return errors.New("invalid private recipient")
	}
	if value, ok := row["self_id"]; ok && (json.Unmarshal(value, &self) != nil || self.String() != account) {
		return errors.New("unexpected private account")
	}

	// 3. 仅转换字符串编号，保留实现端的扩展字段。
	if sender["user_id"][0] == '"' {
		sender["user_id"] = json.RawMessage(from.String())
		encoded, err := json.Marshal(sender)
		if err != nil {
			return fmt.Errorf("encode private sender: %w", err)
		}
		row["sender"] = encoded
	}

	// 4. 来信按发送者核验，自发消息必须能确认收件人。
	if from.String() == account {
		if recipient.String() == peer {
			return nil
		}
		if recipient == "" && user == from && self == from {
			return ErrMissingRecipient
		}
	} else if from.String() == peer && (recipient == "" || recipient.String() == account || recipient.String() == peer) {
		return nil
	}
	return errors.New("cannot confirm private peer")
}
