package action

import (
	"context"
	"encoding/json"
	"strconv"

	sdkaction "github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

const (
	versionInfoAction = "get_version_info"
	snowLumaAppName   = "SnowLuma"
)

// addReaction 只添加当前账号的回应，不改变同一条消息上的其他表情。
func (r Runtime[I]) addReaction(i I, ctx context.Context, target adapter.ChatTarget, p obaction.AddReactionParams) (*sdkaction.Result[*obaction.Receipt], error) {
	return r.writeReaction(i, ctx, target.SID, p, true)
}

// removeReaction 只撤销当前账号的回应，不影响其他参与者。
func (r Runtime[I]) removeReaction(i I, ctx context.Context, target adapter.ChatTarget, p obaction.RemoveReactionParams) (*sdkaction.Result[*obaction.Receipt], error) {
	return r.writeReaction(i, ctx, target.SID, p, false)
}

// writeReaction 保留有效的对象或空回执，不把畸形平台回执传给 Core 校验。
func (r Runtime[I]) writeReaction(i I, ctx context.Context, to string, p obaction.AddReactionParams, set bool) (*sdkaction.Result[*obaction.Receipt], error) {
	raw, failure := setReaction(ctx, r.InstanceID(i), r.AccountID(i), to, p, set, func() (SynchronousCall, *errcode.Error) { return r.Sync(i) })
	var receipt obaction.Receipt
	if failure != nil && len(raw) > 0 && json.Unmarshal(raw, &receipt) != nil {
		raw = nil
	}
	return response[*obaction.Receipt](raw, failure)
}

// reactionUsers 查询指定表情的参与者，不把缺失或畸形列表当作无人回应。
func (r Runtime[I]) reactionUsers(i I, ctx context.Context, target adapter.ChatTarget, p obaction.GetReactionUsersParams) (*sdkaction.Result[obaction.ReactionUsers], error) {
	// 1. 查询和归属校验必须使用同一条连接。
	if _, err := protocol.TargetParams(r.InstanceID(i), target.SID); err != nil {
		return nil, protocol.MapError(err)
	}
	if target.ChatType != message.ChatGroup {
		return nil, errcode.Unsupported.New("reaction users require a group chat")
	}
	call, _, failure := reactionTarget(ctx, r.AccountID(i), target.SID, p, func() (SynchronousCall, *errcode.Error) { return r.Sync(i) })
	if failure != nil {
		return nil, failure
	}
	raw, err := call(ctx, protocol.GetReactionUsersAction, p)
	if err != nil {
		return nil, protocol.MapError(err)
	}

	// 2. 两端共同入口返回字符串 QQ 号，昵称允许为空。
	var result obaction.ReactionUsers
	if err := json.Unmarshal(raw, &result); err != nil || result.Users == nil {
		return nil, errcode.Unavailable.New("invalid onebot reaction user list")
	}
	for _, user := range result.Users {
		id, err := strconv.ParseUint(user.UserID, 10, 64)
		if err != nil || id == 0 {
			return nil, errcode.Unavailable.New("invalid onebot reaction user ID")
		}
	}
	return response[obaction.ReactionUsers](raw, nil)
}

// reactionTarget 在调用方已核验的会话内检查参数，再在返回的连接上确认目标消息。
func reactionTarget(ctx context.Context, accountID, to string, params obaction.AddReactionParams, pin func() (SynchronousCall, *errcode.Error)) (SynchronousCall, int64, *errcode.Error) {
	// 1. 先校验十进制编号。OneBot 消息 ID 可以为负数。
	id, failure := parseMessageID(params.MessageID)
	if failure != nil {
		return nil, 0, failure
	}
	emoji, err := strconv.ParseUint(params.EmojiID, 10, 64)
	if err != nil || strconv.FormatUint(emoji, 10) != params.EmojiID {
		return nil, 0, errcode.InvalidArgument.New("invalid onebot emoji_id")
	}

	// 2. 固定当前连接；否则重连后同一个消息 ID 可能指向另一条消息。
	call, failure := pin()
	if failure != nil {
		return nil, 0, failure
	}
	if failure := verifyMessage(ctx, call, id, to, accountID); failure != nil {
		return nil, 0, failure
	}
	return call, id, nil
}

// verifyMessage 在调用方固定的连接上确认群号或私聊对端，不返回原消息内容。
func verifyMessage(ctx context.Context, call SynchronousCall, id int64, to, accountID string) *errcode.Error {
	location, err := call(ctx, "get_msg", map[string]int64{"message_id": id})
	if err != nil {
		return protocol.MapError(err)
	}
	if err := protocol.VerifyMessageTarget(location, strconv.FormatInt(id, 10), to, accountID); err != nil {
		return errcode.FailedPrecondition.New("cannot verify onebot message belongs to the current session")
	}

	return nil
}

// setReaction 在同一连接完成归属核验和写入；无法确认时不重发。
func setReaction(ctx context.Context, instanceID, accountID, to string, params obaction.AddReactionParams, set bool, pin func() (SynchronousCall, *errcode.Error)) (json.RawMessage, *errcode.Error) {
	// 1. 确认目标归属后再写入。
	if _, err := protocol.TargetParams(instanceID, to); err != nil {
		return nil, protocol.MapError(err)
	}
	call, id, failure := reactionTarget(ctx, accountID, to, params, pin)
	if failure != nil {
		return nil, failure
	}
	wire := struct {
		MessageID int64  `json:"message_id"`
		EmojiID   string `json:"emoji_id"`
		Set       bool   `json:"set"`
	}{MessageID: id, EmojiID: params.EmojiID, Set: set}
	result, err := call(ctx, protocol.SetMessageReactionAction, wire)
	if err != nil {
		return result, protocol.MapError(err)
	}

	// 2. 只有实现端明确确认成功才返回成功。
	if string(result) == "null" {
		return result, confirmSnowLumaReaction(ctx, call, to)
	}
	var ack obaction.Receipt
	if err := json.Unmarshal(result, &ack); err != nil || ack.Result == nil {
		return result, errcode.Unavailable.New("onebot reaction response has no result")
	}
	if !*ack.Result {
		return result, errcode.FailedPrecondition.New("onebot platform did not update the reaction")
	}
	return result, nil
}

// confirmSnowLumaReaction 区分 SnowLuma 的空成功回执和其他实现的缺失确认；不重发写操作。
func confirmSnowLumaReaction(ctx context.Context, call SynchronousCall, to string) *errcode.Error {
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
