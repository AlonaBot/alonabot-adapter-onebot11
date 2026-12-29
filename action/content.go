package action

import "encoding/json"

// GroupContentReceipt 保留公告和精华操作的原始确认字段，包括无法识别的失败值。
// 调用方以动作错误判断成败；同步成功但没有回执正文时，动作返回 nil。
type GroupContentReceipt struct {
	Result  json.RawMessage `json:"result,omitempty"`  // 布尔确认或整型状态码。
	ErrCode json.RawMessage `json:"errCode,omitempty"` // 实现端返回的整型错误码，零表示成功。
}

// EssenceMessageParams 指定设置或取消精华的当前群消息。
type EssenceMessageParams struct {
	MessageID string `json:"message_id" jsonschema:"当前群的平台消息 ID，填十进制字符串，可为负数，勿填消息句柄或消息序号。"`
}

// GetEssenceMessageListParams 请求当前群的精华列表，无附加参数。
type GetEssenceMessageListParams struct{}

// EssenceMessage 区分原消息发送者和设置精华的操作者。
type EssenceMessage struct {
	MessageID    int64           `json:"message_id"`
	SenderID     int64           `json:"sender_id"`
	SenderNick   string          `json:"sender_nick,omitempty"`
	SenderTime   int64           `json:"sender_time,omitempty"` // Unix 秒；实现端可能不提供。
	OperatorID   int64           `json:"operator_id"`
	OperatorNick string          `json:"operator_nick,omitempty"`
	OperatorTime int64           `json:"operator_time,omitempty"` // 设置精华的 Unix 秒。
	Content      json.RawMessage `json:"content,omitempty"`       // 保留实现端返回的消息段或文本。
}

// GetGroupNoticeParams 请求当前群的公告列表，无附加参数。
type GetGroupNoticeParams struct{}

// GroupNotice 保存群公告的标识、发布者和正文。
type GroupNotice struct {
	NoticeID    string             `json:"notice_id"`
	SenderID    int64              `json:"sender_id"`
	PublishTime int64              `json:"publish_time"` // Unix 秒。
	Message     GroupNoticeMessage `json:"message"`
}

// GroupNoticeMessage 保留公告正文和实现端提供的图片元数据。
type GroupNoticeMessage struct {
	Text   string          `json:"text"`
	Images json.RawMessage `json:"images,omitempty"`
}

// SendGroupNoticeParams 指定要在当前群发布的纯文本。
type SendGroupNoticeParams struct {
	Content string `json:"content" jsonschema:"公告正文，填非空纯文本，不支持附图。"`
}

// DeleteGroupNoticeParams 指定当前群中要删除的公告。
type DeleteGroupNoticeParams struct {
	NoticeID string `json:"notice_id" jsonschema:"原样填写当前群公告列表中的 notice_id，勿填消息 ID。"`
}
