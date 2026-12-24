package action

// SetGroupBanParams 保存 set_group_ban 的参数，数字 ID 采用十进制字符串。
type SetGroupBanParams struct {
	UserID   string `json:"user_id" description:"用户 QQ 号的十进制字符串"`
	Duration int64  `json:"duration" description:"禁言秒数，0 表示解除"` // 单位秒；0 解除禁言。
}

// SetGroupWholeBanParams 指定当前群是否开启全员禁言。
type SetGroupWholeBanParams struct {
	Enable bool `json:"enable"`
}

// SetGroupKickParams 保存 set_group_kick 的参数，数字 ID 采用十进制字符串。
type SetGroupKickParams struct {
	UserID           string `json:"user_id" description:"用户 QQ 号的十进制字符串"`
	RejectAddRequest bool   `json:"reject_add_request"` // 踢出后是否拒绝再次入群。
}

// SetGroupCardParams 保存 set_group_card 的参数，数字 ID 采用十进制字符串。
type SetGroupCardParams struct {
	UserID string `json:"user_id" description:"用户 QQ 号的十进制字符串"`
	Card   string `json:"card"` // 空字符串清除群名片。
}

// SetGroupSpecialTitleParams 指定当前群成员的专属头衔，数字 ID 采用十进制字符串。
type SetGroupSpecialTitleParams struct {
	UserID       string `json:"user_id" description:"用户 QQ 号的十进制字符串"`
	SpecialTitle string `json:"special_title"`      // 空字符串清除头衔。
	Duration     *int64 `json:"duration,omitempty"` // 单位秒；nil 采用协议默认值 -1（永久）。
}

// SetGroupAdminParams 保存 set_group_admin 的参数，数字 ID 采用十进制字符串。
type SetGroupAdminParams struct {
	UserID string `json:"user_id" description:"用户 QQ 号的十进制字符串"`
	Enable bool   `json:"enable"`
}

// SetGroupNameParams 指定当前群的新名称。
type SetGroupNameParams struct {
	GroupName string `json:"group_name"`
}

// SetGroupLeaveParams 指定机器人退出当前群时的处理方式。
type SetGroupLeaveParams struct {
	IsDismiss bool `json:"is_dismiss"` // 机器人为群主时是否解散群。
}

// GetGroupInfoParams 指定查询当前群资料时是否跳过平台缓存。
type GetGroupInfoParams struct {
	NoCache bool `json:"no_cache" description:"是否跳过平台缓存"`
}

// GetGroupMemberInfoParams 保存 get_group_member_info 的参数，数字 ID 采用十进制字符串。
type GetGroupMemberInfoParams struct {
	UserID  string `json:"user_id" description:"用户 QQ 号的十进制字符串"`
	NoCache bool   `json:"no_cache" description:"是否跳过平台缓存"`
}

// GetGroupMemberListParams 请求当前群的成员列表，无附加参数。
type GetGroupMemberListParams struct {
}

// GetGroupMessageHistoryParams 指定当前群的历史消息起点和条数。
type GetGroupMessageHistoryParams struct {
	MessageID string `json:"message_id,omitempty" description:"消息 ID 的十进制字符串，可为负数。查询该条及更早的消息，留空取最新消息"`
	Count     int64  `json:"count,omitempty" description:"查询条数，0 表示使用实现端默认值"`
}

// GetMessageParams 保存 get_msg 的参数，数字 ID 采用十进制字符串。
type GetMessageParams struct {
	MessageID string `json:"message_id"`
}

// GetForwardMessageParams 保存 get_forward_msg 的参数，数字 ID 采用十进制字符串。
type GetForwardMessageParams struct {
	ID string `json:"id"`
}

// PokeParams 保存 poke 的参数，数字 ID 采用十进制字符串。
type PokeParams struct {
	UserID string `json:"user_id" description:"用户 QQ 号的十进制字符串"`
}

// AddReactionParams 指定当前会话中的消息及要添加的 QQ 表情。
type AddReactionParams struct {
	MessageID string `json:"message_id"` // 平台消息 ID 的十进制字符串，不是会话句柄。
	EmojiID   string `json:"emoji_id"`   // 实现端支持的 QQ 表情编号，不是 Unicode 字符。
}

// SetFriendAddRequestParams 保存 set_friend_add_request 的参数，数字 ID 采用十进制字符串。
type SetFriendAddRequestParams struct {
	Flag    string `json:"flag"`
	Approve bool   `json:"approve"`
	Remark  string `json:"remark"`
}

// SetGroupAddRequestParams 保存 set_group_add_request 的参数，数字 ID 采用十进制字符串。
type SetGroupAddRequestParams struct {
	Flag    string `json:"flag"`
	SubType string `json:"sub_type"`
	Approve bool   `json:"approve"`
	Reason  string `json:"reason"`
}

// GetStrangerInfoParams 保存 get_stranger_info 的参数，数字 ID 采用十进制字符串。
type GetStrangerInfoParams struct {
	UserID  string `json:"user_id" description:"用户 QQ 号的十进制字符串"`
	NoCache bool   `json:"no_cache" description:"是否跳过平台缓存"`
}

// GetFriendListParams 请求当前账号的好友列表，无附加参数。
type GetFriendListParams struct {
}

// GetGroupListParams 请求当前账号的群列表，无附加参数。
type GetGroupListParams struct {
}

// SendLikeParams 保存 send_like 的参数，数字 ID 采用十进制字符串。
type SendLikeParams struct {
	UserID string `json:"user_id" description:"用户 QQ 号的十进制字符串"`
	Times  int64  `json:"times"`
}

// GetGroupFileURLParams 指定群文件及可选业务编号，会话由 Core 注入。
type GetGroupFileURLParams struct {
	FileID string `json:"file_id"`
	BusID  *int64 `json:"busid,omitempty"` // nil 省略业务编号；指针允许显式传入 0。
}

// GetPrivateFileURLParams 指定私聊文件及可选哈希，会话由 Core 注入。
type GetPrivateFileURLParams struct {
	FileID   string `json:"file_id"`
	FileHash string `json:"file_hash,omitempty"`
}

// FileURL 保存协议端提供的文件下载地址。
type FileURL struct {
	URL string `json:"url"`
}
