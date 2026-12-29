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

	// 3. 先排除整页中的身份冲突。仅在自发消息缺收件人时，在原连接上核实一次实现端。
	chat := privateHistoryTarget{peer: peer.String(), account: account}
	page, err := historyReferences(target.SID, raw, chat.checkRow)
	if err != nil {
		return nil, errcode.Unavailable.New("invalid onebot private history: " + err.Error())
	}
	if chat.needsNapCat {
		rawVersion, err := call(ctx, versionInfoAction, nil)
		if err != nil {
			return nil, protocol.MapError(err)
		}
		var version struct {
			AppName string `json:"app_name"`
		}
		if json.Unmarshal(rawVersion, &version) != nil || version.AppName != napCatAppName {
			return nil, errcode.Unavailable.New("cannot confirm private history recipient")
		}
	}
	return response[obaction.MessageHistory](page, nil)
}

// napCatAppName 仅匹配 NapCat 在 get_version_info 中上报的实现名。
const napCatAppName = "NapCat.Onebot"

// privateHistoryTarget 只记录当前页的核验条件，不能跨请求或连接复用。
type privateHistoryTarget struct {
	peer, account string
	needsNapCat   bool // 有自发消息依赖查询参数 user_id 确认收件人。
}

// checkRow 核对来信发送者或自发消息的收件人。调用者返回整页前还须核实 needsNapCat。
func (chat *privateHistoryTarget) checkRow(row map[string]json.RawMessage) error {
	err := protocol.NormalizePrivateMessage(row, chat.peer, chat.account)
	if errors.Is(err, protocol.ErrMissingRecipient) {
		chat.needsNapCat = true
		return nil
	}
	return err
}
