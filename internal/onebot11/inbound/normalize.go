// Package inbound 将 OneBot 11 上报标准化为 SDK 事件。
package inbound

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/protocol"
	"github.com/AlonaBot/alonabot-adapter-onebot11/perm"
)

// enrichmentTimeout 限制每条上报的可选查询总耗时，避免无应答的查询阻塞后续交付。
const enrichmentTimeout = time.Second

// ErrStringMessage 表示平台使用了不支持的字符串上报格式。
var ErrStringMessage = errors.New("onebot implementation must post messages in array format")

// Normalizer 按交付顺序处理单个实例的上报，不支持并发调用。
type Normalizer struct {
	InstanceID string
	Account    func() adapter.Account                        // 每条上报读取当前账号资料。
	Call       func(context.Context, string, any, any) error // 查询平台以补齐可选信息。
	GroupTitle func(context.Context, int64) string           // 复用 Adapter 持有的群名缓存。
	SafeError  func(error) error                             // 移除诊断错误中的敏感信息。
	Redact     func(string) string                           // 移除上报类别中的敏感信息。
	ignored    uint64                                        // 统计当前交付循环忽略的上报。
}

// onebotPost 只读取标准化所需字段；原始上报始终保留在 Event.PlatformPayload。
type onebotPost struct {
	Time        *int64          `json:"time"` // Unix 秒；指针区分字段缺失与时间 0。
	SelfID      int64           `json:"self_id"`
	PostType    string          `json:"post_type"`
	MessageType string          `json:"message_type"`
	NoticeType  string          `json:"notice_type"`
	SubType     string          `json:"sub_type"`
	MessageID   *int64          `json:"message_id"` // 可缺省，具体事件在归一化边界检查必填项。
	UserID      *int64          `json:"user_id"`
	GroupID     *int64          `json:"group_id"`
	OperatorID  *int64          `json:"operator_id"`
	Message     json.RawMessage `json:"message"`
	Sender      struct {
		Card     string `json:"card"`
		Nickname string `json:"nickname"`
		Role     string `json:"role"`
	} `json:"sender"`
}

// Normalize 校验上报身份和类别，按群名、提及、引用顺序补充信息，再构建 Core 事件。
func (n *Normalizer) Normalize(ctx context.Context, raw json.RawMessage) (*msg.Event, error) {
	// 1. 身份来自已复核的登录账号，错误账号的上报不进入 Core。
	var post onebotPost
	if err := json.Unmarshal(raw, &post); err != nil {
		return nil, fmt.Errorf("decode onebot event: %w", err)
	}
	account := n.Account()
	if strconv.FormatInt(post.SelfID, 10) != account.ID {
		slog.Warn("onebot event skipped: self_id does not match the bound account", "adapter_instance_id", n.InstanceID)
		return nil, nil
	}
	if post.PostType == "message" && len(post.Message) != 0 && post.Message[0] == '"' {
		return nil, ErrStringMessage
	}

	// 2. 标准通知归一化，其余通知与请求走已声明的扩展事件。
	group := post.MessageType == "group"
	switch post.PostType {
	case "message":
		if post.MessageType != "private" && post.MessageType != "group" {
			n.ignore(post)
			return nil, nil
		}
	case "notice", "request":
		group = post.GroupID != nil
	default:
		n.ignore(post)
		return nil, nil
	}
	chatID, chatType := post.UserID, msg.ChatPrivate
	if group {
		chatID, chatType = post.GroupID, msg.ChatGroup
	}
	if post.Time == nil || (chatID == nil && post.PostType == "message") {
		return nil, errors.New("missing onebot event time or chat ID")
	}
	event := &msg.Event{AdapterID: protocol.AdapterID, AdapterInstanceID: n.InstanceID, AccountID: account.ID, OccurredAt: time.Unix(*post.Time, 0), PlatformPayload: raw}

	enrichmentContext, cancelEnrichment := context.WithTimeout(ctx, enrichmentTimeout)
	defer cancelEnrichment()
	event.ChatTitle = post.Sender.Nickname
	if post.GroupID != nil {
		event.ChatTitle = n.GroupTitle(enrichmentContext, *post.GroupID)
	}
	if chatID != nil {
		event.ChatType = chatType
		event.Session = msg.SID(n.InstanceID, chatType, strconv.FormatInt(*chatID, 10), "")
	}

	// 3. 消息与通知分别填充对应的事件字段，Core 保留字段留空。
	switch post.PostType {
	case "message":
		chain, err := parseMessage(post, event.Session)
		if err != nil {
			return nil, err
		}
		n.enrichMentions(enrichmentContext, account, post, chain)
		toMe := n.toMe(enrichmentContext, account.ID, post.MessageType == "private", chain)
		return messageEvent(post, event, chain, toMe), nil
	case "notice":
		switch post.NoticeType {
		case "group_recall", "friend_recall", "group_increase", "group_decrease":
			return noticeEvent(post, event)
		}
	}
	return extensionEvent(post, event)
}

// ignore 统计不支持的上报类别，并记录脱敏后的类别。
func (n *Normalizer) ignore(post onebotPost) {
	n.ignored++
	slog.Debug("onebot event ignored: unsupported category", "adapter_instance_id", n.InstanceID,
		"post_type", n.Redact(post.PostType), "notice_type", n.Redact(post.NoticeType), "ignored", n.ignored)
}

// parseMessage 检查消息必需的标识和数组片段，不查询平台。
func parseMessage(post onebotPost, session string) (msg.Chain, error) {
	if post.MessageID == nil || (post.SubType != "anonymous" && post.UserID == nil) {
		return nil, errors.New("missing onebot message_id or user_id")
	}
	return protocol.MessageChain(post.Message, session)
}

// messageEvent 原地写入消息类型、来源 ID、消息、载荷和非匿名操作者。
// post 须已通过 parseMessage 校验；消息和载荷共享 chain。
func messageEvent(post onebotPost, event *msg.Event, chain msg.Chain, toMe bool) *msg.Event {
	// 权限只写平台事实，隐含关系留给 Core 展开。
	if post.SubType != "anonymous" {
		event.Actor = eventActor(event, *post.UserID)
		name := post.Sender.Card
		if name == "" {
			name = post.Sender.Nickname
		}
		if name != "" {
			event.Actor.DisplayName = name
		}
		if post.MessageType == "group" {
			switch post.Sender.Role {
			case "owner":
				event.Actor.Permissions = []string{perm.GroupOwner}
			case "admin":
				event.Actor.Permissions = []string{perm.GroupAdmin}
			}
		} else if post.SubType == "friend" {
			event.Actor.Permissions = []string{perm.PrivateFriend}
		}
	}

	// 来源消息与新消息 payload 使用同一份 Chain。
	platformID := strconv.FormatInt(*post.MessageID, 10)
	event.Type = "message.created"
	event.SourceEventID = platformID
	event.Message = &msg.PlatformMessage{PlatformMessageID: platformID, Chain: chain}
	event.Payload = &msg.CreatedPayload{PlatformMessageID: platformID, Chain: chain, ToMe: toMe}
	return event
}

// toMe 优先用私聊或直接提及判定消息是否发给本机账号，否则查询引用的发送者。
func (n *Normalizer) toMe(ctx context.Context, accountID string, private bool, chain msg.Chain) bool {
	// 1. 私聊和显式提及已足够判断，无需查询引用消息。
	if private {
		return true
	}
	for _, segment := range chain {
		if mention, ok := segment.(msg.MentionSegment); ok && mention.ExternalUserID == accountID {
			return true
		}
	}

	// 2. 引用只按 get_msg 的实际发送者判断，单次查询失败仍可检查后续引用。
	for _, segment := range chain {
		reference, ok := segment.(msg.ReferenceSegment)
		if !ok {
			continue
		}
		_, platformID, err := msg.ParseRef(reference.Ref)
		if err != nil {
			slog.Debug("onebot reference skipped: invalid reference", "adapter_instance_id", n.InstanceID, "error", n.SafeError(err))
			continue
		}
		var message struct {
			Sender struct {
				UserID *int64 `json:"user_id"`
			} `json:"sender"`
		}
		if err := n.Call(ctx, "get_msg", map[string]any{"message_id": json.Number(platformID)}, &message); err != nil {
			slog.Debug("onebot get_msg failed", "adapter_instance_id", n.InstanceID, "error", n.SafeError(err))
			continue
		}
		if message.Sender.UserID == nil {
			slog.Debug("onebot get_msg response has no sender user_id", "adapter_instance_id", n.InstanceID)
			continue
		}
		if strconv.FormatInt(*message.Sender.UserID, 10) == accountID {
			return true
		}
	}
	return false
}

// noticeEvent 原地写入标准撤回或成员变更事件的类型、载荷及可用操作者。
// 调用方须先筛出这两类通知；缺少撤回消息 ID 或成员用户 ID 时返回错误，不修改 event。
func noticeEvent(post onebotPost, event *msg.Event) (*msg.Event, error) {
	switch post.NoticeType {
	case "group_recall", "friend_recall":
		if post.MessageID == nil {
			return nil, errors.New("missing onebot recall message_id")
		}
		event.Type = "message.deleted"
		event.Payload = &msg.DeletedPayload{PlatformMessageIDs: []string{strconv.FormatInt(*post.MessageID, 10)}}
		if post.OperatorID != nil {
			event.Actor = eventActor(event, *post.OperatorID)
		}
	case "group_increase", "group_decrease":
		if post.UserID == nil {
			return nil, errors.New("missing onebot member user_id")
		}
		payload := &msg.MemberPayload{MemberExternalUserID: strconv.FormatInt(*post.UserID, 10)}
		if post.NoticeType == "group_increase" {
			event.Type = "member.joined"
			event.Payload = payload
		} else {
			event.Type = "member.left"
			event.Payload = payload
		}
		if post.OperatorID != nil && *post.OperatorID != 0 && *post.OperatorID != *post.UserID {
			event.Actor = eventActor(event, *post.OperatorID)
		}
	}
	return event, nil
}

// eventActor 将平台用户标识绑定到当前事件所属的适配器实例。
func eventActor(event *msg.Event, userID int64) *msg.Actor {
	return &msg.Actor{ExternalUserID: strconv.FormatInt(userID, 10), AdapterInstanceID: event.AdapterInstanceID}
}
