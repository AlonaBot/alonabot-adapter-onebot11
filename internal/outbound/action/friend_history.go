package action

import (
	"context"
	"encoding/json"
	"errors"

	sdkaction "github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// friendHistory 仅查询可信私聊目标；失败时不向插件返回未经归属核验的原始消息。
func (r Runtime[I]) friendHistory(i I, ctx context.Context, target adapter.ChatTarget, p obaction.GetFriendMessageHistoryParams) (*sdkaction.Result[obaction.MessageHistory], error) {
	// 1. 只从绑定会话提取对端，不能由调用者指定其他账号。
	params, err := protocol.TargetParams(r.InstanceID(i), target.SID)
	if err != nil {
		return nil, protocol.MapError(err)
	}
	peer, ok := params["user_id"].(json.Number)
	if !ok {
		return nil, errcode.Unsupported.New("friend history requires a private chat")
	}
	if p.Count < 0 {
		return nil, errcode.InvalidArgument.New("invalid onebot history count")
	}
	args := map[string]any{"user_id": peer}
	if p.Count > 0 {
		args["count"] = p.Count
	}

	// 2. 在同一连接上核验锚点。NapCat 和 SnowLuma 默认向历史方向读取，各自使用不同的起点字段。
	call, failure := r.Sync(i)
	if failure != nil {
		return nil, failure
	}
	account := r.AccountID(i)
	if p.MessageID != "" {
		id, failure := parseMessageID(p.MessageID)
		if failure != nil {
			return nil, failure
		}
		if id == 0 {
			return nil, errcode.InvalidArgument.New("zero is not a onebot history anchor")
		}
		if failure := verifyMessage(ctx, call, id, target.SID, account); failure != nil {
			return nil, failure
		}
		args["message_id"], args["message_seq"] = id, p.MessageID
	}
	raw, err := call(ctx, obaction.GetFriendMessageHistoryDef.LocalName(), args)
	if err != nil {
		return nil, protocol.MapError(err)
	}

	// 3. 私聊整页核验通过后才签发句柄，拒绝其他会话或缺少收件人的自发消息。
	page, err := historyReferences(target.SID, raw, func(row map[string]json.RawMessage) error { return checkPrivateRow(row, peer.String(), account) })
	if err != nil {
		return nil, errcode.Unavailable.New("invalid onebot private history: " + err.Error())
	}
	return response[obaction.MessageHistory](page, nil)
}

// checkPrivateRow 用来信发送者或机器人发信的收件人确认会话，不从消息文本推断身份。
func checkPrivateRow(row map[string]json.RawMessage, peer, account string) error {
	var sender struct {
		UserID json.Number `json:"user_id"`
	}
	if string(row["message_type"]) != `"private"` || row["group_id"] != nil || json.Unmarshal(row["sender"], &sender) != nil {
		return errors.New("invalid private message")
	}
	from := sender.UserID
	var recipient, self json.Number
	if value, ok := row["user_id"]; ok {
		var user json.Number
		if json.Unmarshal(value, &user) != nil || user != from {
			return errors.New("inconsistent private sender")
		}
	}
	if value, ok := row["target_id"]; ok && json.Unmarshal(value, &recipient) != nil {
		return errors.New("invalid private recipient")
	}
	if value, ok := row["self_id"]; ok && (json.Unmarshal(value, &self) != nil || self.String() != account) {
		return errors.New("unexpected private account")
	}
	if from.String() == account && recipient.String() == peer {
		return nil
	}
	if from.String() == peer && (recipient == "" || recipient.String() == account || recipient.String() == peer) {
		return nil
	}
	return errors.New("cannot confirm private peer")
}
