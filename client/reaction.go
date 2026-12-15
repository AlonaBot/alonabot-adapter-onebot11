package client

import "encoding/json"

// AddReactionAction 标识插件在当前会话添加一个表情回应的动作。
const AddReactionAction = "add_reaction"

// AddReactionParams 指定当前会话中的消息及要添加的 QQ 表情。
type AddReactionParams struct {
	MessageID string `json:"message_id"` // 平台消息 ID 的十进制字符串，不是会话句柄。
	EmojiID   string `json:"emoji_id"`   // 实现端支持的 QQ 表情编号，不是 Unicode 字符。
}

// AddReaction 添加指定表情，返回实现端的原始回执；重复调用可在同一消息添加不同表情。
func (c *Client) AddReaction(p AddReactionParams) (json.RawMessage, error) {
	return c.Call(AddReactionAction, p)
}
