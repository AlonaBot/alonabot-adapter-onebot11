package inbound

import (
	"encoding/json"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/message"
)

// extensionEvent 原地写入扩展事件的类型、载荷和可用操作者。
// 未知通知或请求使用对应的通用类型，载荷保留完整原文；原文解析失败或已知字段缺失、转换失败时返回错误。
func extensionEvent(post onebotPost, event *message.Event) (*message.Event, error) {
	// 1. 按通知或请求类别选择载荷；未知类别保留完整原文。
	raw := event.PlatformPayload
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	var category string
	if post.PostType == "request" {
		// 无法识别 request_type 时仍交付完整 request 原文。
		if err := json.Unmarshal(fields["request_type"], &category); err == nil {
			category += "_request"
		}
	} else {
		category = post.NoticeType
		if category == "notify" {
			category = post.SubType
		}
	}
	names := map[string][]string{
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

	// 2. 已知载荷仅登记 Schema 声明的字段，数字账号转为公开载荷要求的字符串。
	payload := map[string]json.RawMessage{}
	keys, known := names[category]
	if !known {
		category = post.PostType
		value, err := json.Marshal(string(raw))
		if err != nil {
			return nil, err
		}
		payload["raw"] = value
	} else {
		for _, key := range keys {
			value, ok := fields[key]
			if !ok {
				return nil, fmt.Errorf("missing onebot %s %s", category, key)
			}
			if key == "file" {
				var file map[string]json.RawMessage
				if err := json.Unmarshal(value, &file); err != nil {
					return nil, fmt.Errorf("decode group upload file: %w", err)
				}
				declared := map[string]json.RawMessage{}
				for _, field := range []string{"id", "name", "size", "busid"} {
					part, ok := file[field]
					if !ok {
						return nil, fmt.Errorf("missing group upload file %s", field)
					}
					declared[field] = part
				}
				encoded, err := json.Marshal(declared)
				if err != nil {
					return nil, err
				}
				value = encoded
			}
			if key == "target_id" || key == "user_id" {
				var number json.Number
				if err := json.Unmarshal(value, &number); err != nil {
					return nil, err
				}
				encoded, err := json.Marshal(number.String())
				if err != nil {
					return nil, err
				}
				value = encoded
			}
			payload[key] = value
		}
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	// 3. 操作者优先于涉及的成员，账号与会话沿用标准事件。
	event.Type = "onebot11." + category
	event.Payload = &message.AdapterEventPayload{Version: 1, PayloadJSON: string(encoded)}
	if post.UserID != nil {
		event.Actor = eventActor(event, *post.UserID)
	}
	if post.OperatorID != nil && *post.OperatorID != 0 {
		event.Actor = eventActor(event, *post.OperatorID)
	}
	return event, nil
}
