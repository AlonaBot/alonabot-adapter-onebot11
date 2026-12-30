package action

import "encoding/json"

// User 保存好友或陌生人资料，数字 ID 保留 int64 精度。
type User struct {
	UserID   int64  `json:"user_id,omitempty"`
	Nickname string `json:"nickname,omitempty"`
	Remark   string `json:"remark,omitempty"`
	Card     string `json:"card,omitempty"`
	Sex      string `json:"sex,omitempty"`
	Age      int64  `json:"age,omitempty"`
}

// ReactionUsers 保留实现端返回的表情参与者，可能来自缓存或受平台条数限制。
type ReactionUsers struct {
	Users []ReactionUser `json:"emoji_like_list"`
}

// ReactionUser 保存一个回应账号，平台可能省略昵称。
type ReactionUser struct {
	UserID   string `json:"user_id"`
	Nickname string `json:"nick_name,omitempty"`
}

// Group 保存群资料。
type Group struct {
	GroupID        int64  `json:"group_id"`
	GroupName      string `json:"group_name"`
	MemberCount    int64  `json:"member_count,omitempty"`
	MaxMemberCount int64  `json:"max_member_count,omitempty"`
}

// Member 保存群成员资料。
type Member struct {
	User
	GroupID         int64  `json:"group_id"`
	Card            string `json:"card,omitempty"`
	Role            string `json:"role"`
	Area            string `json:"area,omitempty"`
	JoinTime        int64  `json:"join_time,omitempty"`      // Unix 秒。
	LastSentTime    int64  `json:"last_sent_time,omitempty"` // Unix 秒。
	Level           string `json:"level,omitempty"`
	Title           string `json:"title,omitempty"`
	TitleExpireTime int64  `json:"title_expire_time,omitempty"` // 平台返回的到期 Unix 秒，保留其永久头衔约定。
	CardChangeable  bool   `json:"card_changeable,omitempty"`
	Unfriendly      bool   `json:"unfriendly,omitempty"`
}

// Message 保存查询消息，Message 保留原始段数组与实现端扩展。
type Message struct {
	MessageRef  string          `json:"message_ref,omitempty"` // 历史查询中由适配器按可信会话生成。
	MessageID   int64           `json:"message_id,omitempty"`
	RealID      int64           `json:"real_id,omitempty"`
	Time        int64           `json:"time,omitempty"` // Unix 秒。
	MessageType string          `json:"message_type,omitempty"`
	Group       bool            `json:"group,omitempty"`
	Sender      User            `json:"sender,omitempty"`
	Message     json.RawMessage `json:"message,omitempty"`
}

// MessageHistory 按行序列出已核验的消息句柄，缺少消息 ID 的行不计入列表。
type MessageHistory struct {
	AlonaBotMessageRefs []string  `json:"alonabot_message_refs,omitempty"`
	Messages            []Message `json:"messages,omitempty"`
}

// ForwardMessage 保存标准节点序列和实现端提供的消息序列。
type ForwardMessage struct {
	Message  []ForwardNode `json:"message,omitempty"`  // OneBot 11 标准响应
	Messages []Message     `json:"messages,omitempty"` // SnowLuma 响应
}

// ForwardNode 保存合并转发响应中的 node 消息段。
type ForwardNode struct {
	Type string          `json:"type"`
	Data ForwardNodeData `json:"data"`
}

// ForwardNodeData 保存转发节点的发送者及原始内容。
type ForwardNodeData struct {
	UserID    json.Number     `json:"user_id,omitempty"` // 接受十进制字符串或整数，保留数字精度
	Nickname  string          `json:"nickname,omitempty"`
	Name      string          `json:"name,omitempty"`
	Sender    User            `json:"sender,omitempty"`
	Time      int64           `json:"time,omitempty"` // Unix 秒；未提供时为 0。
	ID        json.Number     `json:"id,omitempty"`
	MessageID json.Number     `json:"message_id,omitempty"`
	Content   json.RawMessage `json:"content,omitempty"` // 消息段数组或 CQ 码字符串
}
