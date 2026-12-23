// Package inbound 将 OneBot 11 上报标准化为 SDK 事件。
package inbound

import (
	"encoding/json"
	"errors"
	"strconv"
	"time"

	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// Post 只读取标准化所需字段；原始上报始终保留在 Event.PlatformPayload。
type Post struct {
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

// BaseEvent 校验时间与会话标识，保留原始载荷并构造事件公共字段。
func (post Post) BaseEvent(raw json.RawMessage, instanceID, accountID string, group bool) (*msg.Event, error) {
	chatID, chatType := post.UserID, msg.ChatPrivate
	if group {
		chatID, chatType = post.GroupID, msg.ChatGroup
	}
	if post.Time == nil || (chatID == nil && post.PostType == "message") {
		return nil, errors.New("missing onebot event time or chat ID")
	}
	event := &msg.Event{AdapterID: protocol.AdapterID, AdapterInstanceID: instanceID, AccountID: accountID, OccurredAt: time.Unix(*post.Time, 0), PlatformPayload: raw}

	if chatID != nil {
		event.ChatType = chatType
		event.Session = msg.SID(instanceID, chatType, strconv.FormatInt(*chatID, 10), "")
	}
	return event, nil
}

// NonMessageEvent 将标准通知映射为 SDK 事件，其余通知和请求按扩展声明投影。
func (post Post) NonMessageEvent(event *msg.Event) (*msg.Event, error) {
	if post.PostType == "notice" {
		switch post.NoticeType {
		case "group_recall", "friend_recall", "group_increase", "group_decrease":
			return noticeEvent(post, event)
		}
	}
	return extensionEvent(post, event)
}

// ParseMessage 检查消息必需的标识和数组片段，不查询平台。
func (post Post) ParseMessage(session string) (msg.Chain, error) {
	if post.MessageID == nil || (post.SubType != "anonymous" && post.UserID == nil) {
		return nil, errors.New("missing onebot message_id or user_id")
	}
	return protocol.MessageChain(post.Message, session)
}

// MessageEvent 原地写入消息类型、来源 ID、消息、载荷和非匿名操作者。
// post 须已通过 ParseMessage 校验；消息和载荷共享 chain。
func (post Post) MessageEvent(event *msg.Event, chain msg.Chain, toMe bool, permissions []string) *msg.Event {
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
		event.Actor.Permissions = permissions
	}

	// 来源消息与新消息 payload 使用同一份 Chain。
	platformID := strconv.FormatInt(*post.MessageID, 10)
	event.Type = "message.created"
	event.SourceEventID = platformID
	event.Message = &msg.PlatformMessage{PlatformMessageID: platformID, Chain: chain}
	event.Payload = &msg.CreatedPayload{PlatformMessageID: platformID, Chain: chain, ToMe: toMe}
	return event
}

// noticeEvent 原地写入标准撤回或成员变更事件的类型、载荷及可用操作者。
// 调用方须先筛出这两类通知；缺少撤回消息 ID 或成员用户 ID 时返回错误，不修改 event。
func noticeEvent(post Post, event *msg.Event) (*msg.Event, error) {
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
