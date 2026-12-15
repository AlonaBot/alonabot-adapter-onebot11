package inbound

import (
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/protocol"
)

// extensionEvent 原地写入扩展事件的类型、载荷和可用操作者。
// 未知通知或请求使用对应的通用类型并保留完整原文；解析或投影失败时不修改 event。
func extensionEvent(post onebotPost, event *message.Event) (*message.Event, error) {
	// 1. 先解码原文，再按通知或请求规则识别类别。
	raw := event.PlatformPayload
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	category := extensionCategory(post, fields)

	// 2. 已知类别仅投影公开字段；未知类别保留原文字符串。
	payload, err := extensionPayload(category, fields)
	if err != nil {
		return nil, err
	}
	if payload == nil {
		category = post.PostType
		payload = map[string]any{"raw": string(raw)}
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	// 3. 载荷构建成功后再写回；非零操作者优先于涉及的成员。
	event.Type = protocol.AdapterID + "." + category
	event.Payload = &message.AdapterEventPayload{Version: 1, PayloadJSON: string(encoded)}
	actorID := post.UserID
	if post.OperatorID != nil && *post.OperatorID != 0 {
		actorID = post.OperatorID
	}
	if actorID != nil {
		event.Actor = eventActor(event, *actorID)
	}
	return event, nil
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
