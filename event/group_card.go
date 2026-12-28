package event

import (
	"encoding/json"
	"errors"
)

// GroupCardPayload 保存名片发生变化的群成员及前后值，空字符串表示未设置名片。
type GroupCardPayload struct {
	UserID  string `json:"user_id"`
	CardOld string `json:"card_old"`
	CardNew string `json:"card_new"`
}

// GroupCard 从 Notice 中读取群名片变化。其他通知返回 (nil, nil)，目标通知缺少字段时返回错误。
func (p GenericPayload) GroupCard() (*GroupCardPayload, error) {
	var header struct {
		NoticeType string `json:"notice_type"`
	}
	if err := json.Unmarshal([]byte(p.Raw), &header); err != nil {
		return nil, err
	}
	if header.NoticeType != "group_card" {
		return nil, nil
	}
	var fields struct {
		UserID  json.Number `json:"user_id"`
		CardOld *string     `json:"card_old"`
		CardNew *string     `json:"card_new"`
	}
	if err := json.Unmarshal([]byte(p.Raw), &fields); err != nil {
		return nil, err
	}
	id, err := fields.UserID.Int64()
	if err != nil || id <= 0 || fields.CardOld == nil || fields.CardNew == nil {
		return nil, errors.New("invalid onebot group card notice")
	}
	return &GroupCardPayload{UserID: fields.UserID.String(), CardOld: *fields.CardOld, CardNew: *fields.CardNew}, nil
}
