package onebot11

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/protocol"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/transport"
)

const (
	setMessageReactionAction = "set_msg_emoji_like"
	versionInfoAction        = "get_version_info"
	snowLumaAppName          = "SnowLuma"
)

// reactionBinding 注册会话内添加表情回应的类型化入口。
func reactionBinding() adapter.ActionBinding[*instance] {
	definition := action.Action[client.AddReactionParams, map[string]any](protocol.AdapterID+"."+client.AddReactionAction, 1, action.ScopeChat)
	return adapter.HandleAction(definition, func(i *instance, ctx context.Context, to string, params client.AddReactionParams) (*adapter.ActionResult[map[string]any], *errcode.Error) {
		raw, failure := i.addReaction(ctx, to, params)
		// 动作结果只允许对象或 null；不把畸形平台回执传给 Core 校验。
		if len(raw) == 0 || raw[0] != '{' && string(raw) != "null" {
			return nil, failure
		}
		return &adapter.ActionResult[map[string]any]{Raw: raw}, failure
	})
}

// addReaction 只在已复核的同一连接上查询消息归属，再给该消息添加一个表情。
func (i *instance) addReaction(ctx context.Context, to string, params client.AddReactionParams) (json.RawMessage, *errcode.Error) {
	// 1. 先校验可信会话和十进制编号。OneBot 消息 ID 可以为负数。
	if _, err := protocol.TargetParams(i.id, to); err != nil {
		return nil, protocol.MapError(err)
	}
	id, err := strconv.ParseInt(params.MessageID, 10, 64)
	if err != nil || strconv.FormatInt(id, 10) != params.MessageID {
		return nil, errcode.InvalidArgument.New("invalid onebot message_id")
	}
	emoji, err := strconv.ParseUint(params.EmojiID, 10, 64)
	if err != nil || strconv.FormatUint(emoji, 10) != params.EmojiID {
		return nil, errcode.InvalidArgument.New("invalid onebot emoji_id")
	}

	// 2. 固定当前连接；否则重连后同一个消息 ID 可能指向另一条消息。
	i.mu.Lock()
	source := i.conn
	i.mu.Unlock()
	if source == nil {
		return nil, errcode.Unavailable.New("onebot connection is closed")
	}
	var location transport.SynchronousData
	if err := i.exchange(ctx, source, "get_msg", map[string]int64{"message_id": id}, &location); err != nil {
		return nil, protocol.MapError(err)
	}
	if err := protocol.VerifyMessageTarget(location.Raw, params.MessageID, to, i.account.ID); err != nil {
		return nil, errcode.FailedPrecondition.New("cannot verify onebot message belongs to the current session")
	}

	// 3. 只有实现端明确确认成功才返回成功。
	wire := struct {
		MessageID int64  `json:"message_id"`
		EmojiID   string `json:"emoji_id"`
		Set       bool   `json:"set"`
	}{MessageID: id, EmojiID: params.EmojiID, Set: true}
	var response transport.SynchronousData
	if err := i.exchange(ctx, source, setMessageReactionAction, wire, &response); err != nil {
		return response.Raw, protocol.MapError(err)
	}
	result := response.Raw
	if string(result) == "null" {
		return result, i.confirmSnowLumaReaction(ctx, source, to)
	}
	var ack struct {
		Result *bool `json:"result"`
	}
	if err := json.Unmarshal(result, &ack); err != nil || ack.Result == nil {
		return result, errcode.Unavailable.New("onebot reaction response has no result")
	}
	if !*ack.Result {
		return result, errcode.FailedPrecondition.New("onebot platform did not add the reaction")
	}
	return result, nil
}

// confirmSnowLumaReaction 区分 SnowLuma 的空成功回执和其他实现的缺失确认；不重发写操作。
func (i *instance) confirmSnowLumaReaction(ctx context.Context, source *receiveConnection, to string) *errcode.Error {
	var response transport.SynchronousData
	if err := i.exchange(ctx, source, versionInfoAction, nil, &response); err != nil {
		return protocol.MapError(err)
	}
	var version struct {
		AppName string `json:"app_name"`
	}
	if err := json.Unmarshal(response.Raw, &version); err != nil || version.AppName != snowLumaAppName {
		return errcode.Unavailable.New("onebot reaction response has no result")
	}
	if _, chatType, _, _, _ := message.ParseSID(to); chatType != message.ChatGroup {
		return errcode.Unsupported.New("SnowLuma supports emoji reactions only in group chats")
	}
	return nil
}
