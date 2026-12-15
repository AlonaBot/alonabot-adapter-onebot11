package addreaction

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/binding"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

const (
	setMessageReactionAction = "set_msg_emoji_like"
	versionInfoAction        = "get_version_info"
	snowLumaAppName          = "SnowLuma"
)

// Bind 注册会话内添加表情回应的类型化入口。
func Bind[I adapter.Instance](runtime binding.Runtime[I]) adapter.ActionBinding[I] {
	definition := action.Action[client.AddReactionParams, map[string]any](protocol.AdapterID+"."+client.AddReactionAction, 1, action.ScopeChat)
	return adapter.HandleAction(definition, func(i I, ctx context.Context, to string, params client.AddReactionParams) (*adapter.ActionResult[map[string]any], *errcode.Error) {
		raw, failure := addReaction(ctx, runtime.InstanceID(i), runtime.AccountID(i), to, params, func() (binding.SynchronousCall, *errcode.Error) { return runtime.Sync(i) })
		// 动作结果只允许对象或 null；不把畸形平台回执传给 Core 校验。
		if len(raw) == 0 || raw[0] != '{' && string(raw) != "null" {
			return nil, failure
		}
		return &adapter.ActionResult[map[string]any]{Raw: raw}, failure
	})
}

// addReaction 只在已复核的同一连接上查询消息归属，再给该消息添加一个表情。
func addReaction(ctx context.Context, instanceID, accountID, to string, params client.AddReactionParams, pin func() (binding.SynchronousCall, *errcode.Error)) (json.RawMessage, *errcode.Error) {
	// 1. 先校验可信会话和十进制编号。OneBot 消息 ID 可以为负数。
	if _, err := protocol.TargetParams(instanceID, to); err != nil {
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
	call, failure := pin()
	if failure != nil {
		return nil, failure
	}
	location, err := call(ctx, "get_msg", map[string]int64{"message_id": id})
	if err != nil {
		return nil, protocol.MapError(err)
	}
	if err := protocol.VerifyMessageTarget(location, params.MessageID, to, accountID); err != nil {
		return nil, errcode.FailedPrecondition.New("cannot verify onebot message belongs to the current session")
	}

	// 3. 只有实现端明确确认成功才返回成功。
	wire := struct {
		MessageID int64  `json:"message_id"`
		EmojiID   string `json:"emoji_id"`
		Set       bool   `json:"set"`
	}{MessageID: id, EmojiID: params.EmojiID, Set: true}
	result, err := call(ctx, setMessageReactionAction, wire)
	if err != nil {
		return result, protocol.MapError(err)
	}
	if string(result) == "null" {
		return result, confirmSnowLumaReaction(ctx, call, to)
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
func confirmSnowLumaReaction(ctx context.Context, call binding.SynchronousCall, to string) *errcode.Error {
	response, err := call(ctx, versionInfoAction, nil)
	if err != nil {
		return protocol.MapError(err)
	}
	var version struct {
		AppName string `json:"app_name"`
	}
	if err := json.Unmarshal(response, &version); err != nil || version.AppName != snowLumaAppName {
		return errcode.Unavailable.New("onebot reaction response has no result")
	}
	if _, chatType, _, _, _ := message.ParseSID(to); chatType != message.ChatGroup {
		return errcode.Unsupported.New("SnowLuma supports emoji reactions only in group chats")
	}
	return nil
}
