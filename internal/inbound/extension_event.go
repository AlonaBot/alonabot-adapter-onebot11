package inbound

import (
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/event"
)

// extensionEvent 原地写入扩展事件的类型、载荷和可用操作者。
// 未知通知或请求使用对应的通用类型并保留完整原文；解析或投影失败时不修改 event。
func extensionEvent(post onebotPost, incoming *message.Event) (*message.Event, error) {
	// 1. 先解码原文，再按通知或请求规则识别类别。
	raw := incoming.PlatformPayload
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	category := extensionCategory(post, fields)

	// 2. 无会话的上报交给账号事件；其他已知类型投影公开字段。
	projection, known := extensionFields[category]
	if !known || incoming.Session == "" {
		base := *incoming
		if actorID := eventActorID(post); actorID != nil {
			base.Actor = eventActor(incoming, *actorID)
		}
		return genericEvent(post.PostType, base, event.GenericPayload{Raw: string(raw)})
	}
	payload, err := extensionPayload(category, projection.fields, fields)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	// 3. 载荷构建成功后再写回；非零操作者优先于涉及的成员。
	incoming.Type = projection.definition.Name()
	incoming.Payload = &message.AdapterEventPayload{Version: projection.definition.Version(), PayloadJSON: string(encoded)}
	if actorID := eventActorID(post); actorID != nil {
		incoming.Actor = eventActor(incoming, *actorID)
	}
	return incoming, nil
}

// genericEvent 根据平台类别与会话归属选择通用事件声明。
func genericEvent(postType string, base message.Event, raw event.GenericPayload) (*message.Event, error) {
	if postType == "request" {
		if base.Session == "" {
			return event.AccountRequest.New(base, raw)
		}
		return event.Request.New(base, raw)
	}
	if base.Session == "" {
		return event.AccountNotice.New(base, raw)
	}
	return event.Notice.New(base, raw)
}

// eventActorID 优先返回非零操作者，其次返回涉及的用户。
func eventActorID(post onebotPost) *int64 {
	if post.OperatorID != nil && *post.OperatorID != 0 {
		return post.OperatorID
	}
	return post.UserID
}

// extensionCategory 从上报及其原始字段识别扩展类别。
// request_type 无法解码时返回空类别，以便交付完整请求原文。
func extensionCategory(post onebotPost, fields map[string]json.RawMessage) string {
	if post.PostType == "request" {
		var requestType string
		if err := json.Unmarshal(fields["request_type"], &requestType); err != nil {
			return ""
		}
		return requestType + "_request"
	}
	if post.NoticeType == "notify" {
		return post.SubType
	}
	return post.NoticeType
}
