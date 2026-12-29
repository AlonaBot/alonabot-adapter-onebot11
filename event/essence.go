package event

import (
	"encoding/json"
	"errors"
	"fmt"
)

// EssencePayload 区分原消息发送者和变更精华标记的群管理者。
type EssencePayload struct {
	SubType    string `json:"sub_type"`   // add 表示设置，delete 表示取消。
	MessageID  string `json:"message_id"` // 平台消息 ID，可为负数。
	SenderID   string `json:"sender_id"`
	OperatorID string `json:"operator_id"`
}

// Essence 从通用通知读取精华变化。其他通知返回 nil, nil；不完整的精华通知返回错误。
func (p GenericPayload) Essence() (*EssencePayload, error) {
	var notice struct {
		NoticeType string `json:"notice_type"`
	}
	if err := json.Unmarshal([]byte(p.Raw), &notice); err != nil {
		return nil, fmt.Errorf("decode onebot notice: %w", err)
	}
	if notice.NoticeType != "essence" {
		return nil, nil
	}

	var change struct {
		GroupID    json.Number `json:"group_id"`
		SubType    string      `json:"sub_type"`
		MessageID  json.Number `json:"message_id"`
		SenderID   json.Number `json:"sender_id"`
		OperatorID json.Number `json:"operator_id"`
	}
	if err := json.Unmarshal([]byte(p.Raw), &change); err != nil {
		return nil, fmt.Errorf("decode onebot essence notice: %w", err)
	}
	group, groupErr := change.GroupID.Int64()
	if groupErr != nil || group <= 0 {
		return nil, errors.New("invalid onebot essence group ID")
	}
	_, messageErr := change.MessageID.Int64()
	sender, senderErr := change.SenderID.Int64()
	operator, operatorErr := change.OperatorID.Int64()
	if change.SubType != "add" && change.SubType != "delete" || messageErr != nil || senderErr != nil || operatorErr != nil || sender <= 0 || operator <= 0 {
		return nil, errors.New("invalid onebot essence notice")
	}
	return &EssencePayload{SubType: change.SubType, MessageID: change.MessageID.String(), SenderID: change.SenderID.String(), OperatorID: change.OperatorID.String()}, nil
}
