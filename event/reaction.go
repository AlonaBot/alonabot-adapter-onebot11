package event

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

// ReactionChangedPayload 统一群表情通知中的操作方向和消息编号；会话及操作者取自 SDK 事件。
type ReactionChangedPayload struct {
	MessageID string     `json:"message_id"`
	Added     bool       `json:"is_add"` // true 表示添加，false 表示撤销。
	Likes     []Reaction `json:"likes"`
}

// Reaction 保留变化通知中的表情编号和可选计数；计数不代表独占权。
type Reaction struct {
	EmojiID string `json:"emoji_id"`
	Count   *int64 `json:"count,omitempty"`
}

// ReactionChanged 从 Notice 的原文解析群表情变化。其他通知返回 nil, nil，无法判定方向时返回错误。
func (p GenericPayload) ReactionChanged() (*ReactionChangedPayload, error) {
	// 1. 仅按通知类别选择解码器，不限制其他通知的同名字段。
	raw := []byte(p.Raw)
	var header struct {
		NoticeType string `json:"notice_type"`
	}
	if err := json.Unmarshal(raw, &header); err != nil {
		return nil, fmt.Errorf("decode onebot notice: %w", err)
	}
	if header.NoticeType != "group_msg_emoji_like" {
		return nil, nil
	}

	// 2. NapCat 提供 is_add，SnowLuma 提供 sub_type；两者同时出现时必须一致。
	var payload struct {
		GroupID   json.Number `json:"group_id"`
		MessageID json.Number `json:"message_id"`
		Added     *bool       `json:"is_add"`
		SubType   string      `json:"sub_type"`
		Likes     []Reaction  `json:"likes"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("decode onebot reaction: %w", err)
	}
	if id, err := payload.GroupID.Int64(); err != nil || id <= 0 {
		return nil, errors.New("invalid onebot reaction group ID")
	}
	if payload.SubType != "" {
		added := payload.SubType == "add"
		if (!added && payload.SubType != "remove") || (payload.Added != nil && *payload.Added != added) {
			return nil, errors.New("invalid onebot reaction direction")
		}
		payload.Added = &added
	}
	if _, err := payload.MessageID.Int64(); err != nil || payload.Added == nil || len(payload.Likes) == 0 {
		return nil, errors.New("incomplete onebot reaction notice")
	}
	for _, like := range payload.Likes {
		if _, err := strconv.ParseUint(like.EmojiID, 10, 64); err != nil || like.Count != nil && *like.Count < 0 {
			return nil, errors.New("invalid onebot reaction entry")
		}
	}
	return &ReactionChangedPayload{MessageID: payload.MessageID.String(), Added: *payload.Added, Likes: payload.Likes}, nil
}
