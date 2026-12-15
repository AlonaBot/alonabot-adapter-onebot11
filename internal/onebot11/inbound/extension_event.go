package inbound

import (
	"encoding/json"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/message"
)

// extensionFields 按公开载荷列出字段，列表顺序决定第一个字段错误；初始化后只读取。
var extensionFields = map[string][]string{
	"poke":           {"target_id"},
	"lucky_king":     {"target_id"},
	"honor":          {"honor_type"},
	"group_admin":    {"sub_type", "user_id"},
	"group_ban":      {"sub_type", "user_id", "duration"},
	"group_upload":   {"file"},
	"friend_add":     {},
	"friend_request": {"comment", "flag"},
	"group_request":  {"sub_type", "comment", "flag"},
	"input_status":   {"status_text", "event_type"},
}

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
	event.Type = "onebot11." + category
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

// extensionPayload 按类别投影公开字段，返回第一个缺失或转换错误。
// 未知类别返回 nil 载荷；已知但无字段的 friend_add 返回空对象。
func extensionPayload(category string, fields map[string]json.RawMessage) (map[string]any, error) {
	names, known := extensionFields[category]
	if !known {
		return nil, nil
	}

	payload := make(map[string]any, len(names))
	for _, name := range names {
		value, ok := fields[name]
		if !ok {
			return nil, fmt.Errorf("missing onebot %s %s", category, name)
		}

		projected, err := projectExtensionValue(name, value)
		if err != nil {
			return nil, err
		}
		payload[name] = projected
	}
	return payload, nil
}

// projectExtensionValue 转换账号与群文件字段，其他字段保留原始 JSON。
func projectExtensionValue(name string, value json.RawMessage) (any, error) {
	switch name {
	case "target_id", "user_id":
		return extensionAccount(value)
	case "file":
		return projectUploadFile(value)
	default:
		return value, nil
	}
}

// extensionAccount 将账号字段转换为公开载荷要求的字符串，不经浮点数以保留原始精度。
func extensionAccount(value json.RawMessage) (string, error) {
	var number json.Number
	if err := json.Unmarshal(value, &number); err != nil {
		return "", err
	}
	return number.String(), nil
}

// projectUploadFile 只保留群文件公开字段，按声明顺序报告首个缺失字段，并保留解码错误链。
func projectUploadFile(value json.RawMessage) (map[string]json.RawMessage, error) {
	var file map[string]json.RawMessage
	if err := json.Unmarshal(value, &file); err != nil {
		return nil, fmt.Errorf("decode group upload file: %w", err)
	}

	declared := make(map[string]json.RawMessage, 4)
	for _, name := range [...]string{"id", "name", "size", "busid"} {
		part, ok := file[name]
		if !ok {
			return nil, fmt.Errorf("missing group upload file %s", name)
		}
		declared[name] = part
	}
	return declared, nil
}
