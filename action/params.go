package action

// SetGroupBanParams 保存 set_group_ban 的参数，数字 ID 采用十进制字符串。
type SetGroupBanParams struct {
	UserID   string `json:"user_id" jsonschema:"目标成员的 QQ 号，填十进制字符串，可取自消息发送者、@ 对象或群成员列表。"`
	Duration int64  `json:"duration" jsonschema:"禁言时长，单位为秒。填正整数禁言，填 0 解除禁言。"`
}

// SetGroupWholeBanParams 指定当前群是否开启全员禁言。
type SetGroupWholeBanParams struct {
	Enable bool `json:"enable" jsonschema:"填 true 开启全员禁言，填 false 关闭。"`
}

// SetGroupKickParams 保存 set_group_kick 的参数，数字 ID 采用十进制字符串。
type SetGroupKickParams struct {
	UserID           string `json:"user_id" jsonschema:"目标成员的 QQ 号，填十进制字符串，可取自消息发送者、@ 对象或群成员列表。"`
	RejectAddRequest bool   `json:"reject_add_request" jsonschema:"填 true 拒绝该成员再次申请入群，填 false 允许再次申请。"`
}

// SetGroupCardParams 保存 set_group_card 的参数，数字 ID 采用十进制字符串。
type SetGroupCardParams struct {
	UserID string `json:"user_id" jsonschema:"目标成员的 QQ 号，填十进制字符串，可取自消息发送者、@ 对象或群成员列表。"`
	Card   string `json:"card" jsonschema:"成员在当前群显示的名片，填空字符串清除名片。"`
}

// SetGroupSpecialTitleParams 指定当前群成员的专属头衔，数字 ID 采用十进制字符串。
type SetGroupSpecialTitleParams struct {
	UserID       string `json:"user_id" jsonschema:"目标成员的 QQ 号，填十进制字符串，可取自消息发送者、@ 对象或群成员列表。"`
	SpecialTitle string `json:"special_title" jsonschema:"成员在当前群的专属头衔，填空字符串清除头衔。"`
	Duration     *int64 `json:"duration,omitempty" jsonschema:"头衔有效期，单位为秒，协议默认值为 -1（永久）。省略时采用平台默认值，填 0 的效果由平台决定。"`
}

// SetGroupAdminParams 保存 set_group_admin 的参数，数字 ID 采用十进制字符串。
type SetGroupAdminParams struct {
	UserID string `json:"user_id" jsonschema:"目标成员的 QQ 号，填十进制字符串，可取自消息发送者、@ 对象或群成员列表。"`
	Enable bool   `json:"enable" jsonschema:"填 true 将该成员设为管理员，填 false 撤销管理员身份。"`
}

// SetGroupNameParams 指定当前群的新名称。
type SetGroupNameParams struct {
	GroupName string `json:"group_name" jsonschema:"当前群要改用的新名称。"`
}

// SetGroupLeaveParams 指定机器人退出当前群时的处理方式。
type SetGroupLeaveParams struct {
	IsDismiss bool `json:"is_dismiss" jsonschema:"机器人是群主且要解散当前群时填 true，仅退出时填 false。"`
}

// GetGroupInfoParams 指定查询当前群资料时是否跳过平台缓存。
type GetGroupInfoParams struct {
	NoCache bool `json:"no_cache" jsonschema:"填 true 跳过平台缓存，填 false 允许使用缓存。"`
}

// GetGroupMemberInfoParams 保存 get_group_member_info 的参数，数字 ID 采用十进制字符串。
type GetGroupMemberInfoParams struct {
	UserID  string `json:"user_id" jsonschema:"目标成员的 QQ 号，填十进制字符串，可取自消息发送者、@ 对象或群成员列表。"`
	NoCache bool   `json:"no_cache" jsonschema:"填 true 跳过平台缓存，填 false 允许使用缓存。"`
}

// GetGroupMemberListParams 请求当前群的成员列表，无附加参数。
type GetGroupMemberListParams struct {
}

// GetGroupMessageHistoryParams 指定当前群的历史消息起点和条数。
type GetGroupMessageHistoryParams struct {
	MessageID string `json:"message_id,omitempty" jsonschema:"填当前群平台消息 ID 的十进制字符串，可为负数，勿填消息句柄。省略或留空取最新消息，续页填上一页最早消息的 ID，查询该条及更早的消息。"`
	Count     int64  `json:"count,omitempty" jsonschema:"每页消息条数，填正整数。填 0 或省略时使用平台默认值，SnowLuma 默认为 20 条。"`
}

// GetFriendMessageHistoryParams 指定当前私聊的历史起点和条数，对端由会话确定。
type GetFriendMessageHistoryParams struct {
	MessageID string `json:"message_id,omitempty" jsonschema:"当前私聊的非零平台消息 ID，可为负数。省略取最新消息，续页选上一页时间最早且可核验的消息，起点可能重复。NapCat 缺少自发消息收件人时，只能用对方发来的消息作为起点。"`
	Count     int64  `json:"count,omitempty" jsonschema:"每页条数，填正整数。0 或省略时使用平台默认值。"`
}

// GetMessageParams 保存 get_msg 的参数，数字 ID 采用十进制字符串。
type GetMessageParams struct {
	MessageID string `json:"message_id" jsonschema:"取消息事件或发送回执中的 message_id，填十进制字符串，可为负数，勿填消息句柄。"`
}

// GetForwardMessageParams 指定合并转发资源。
type GetForwardMessageParams struct {
	ID string `json:"id" jsonschema:"原样填写合并转发消息段 forward 的 data.id，勿填外层消息的 message_id。"`
}

// PokeParams 保存 poke 的参数，数字 ID 采用十进制字符串。
type PokeParams struct {
	UserID string `json:"user_id" jsonschema:"群聊填目标成员 QQ 号的十进制字符串，私聊填对方的 QQ 号，实际只会戳当前私聊对象。"`
}

// AddReactionParams 指定当前会话中的消息及要添加的 QQ 表情。
type AddReactionParams struct {
	MessageID string `json:"message_id" jsonschema:"取当前会话中目标消息的 message_id，填十进制字符串，可为负数，勿填消息句柄。"`
	EmojiID   string `json:"emoji_id" jsonschema:"平台支持的 QQ 表情回应编号，填无符号十进制字符串，如 76 或 128077，勿直接填表情字符。"`
}

// RemoveReactionParams 指定要撤销自身回应的消息及 QQ 表情。
type RemoveReactionParams = AddReactionParams

// GetReactionUsersParams 指定要查询的群消息及 QQ 表情。
type GetReactionUsersParams = AddReactionParams

// SetFriendAddRequestParams 指定好友申请的处理方式。
type SetFriendAddRequestParams struct {
	Flag    string `json:"flag" jsonschema:"原样填写好友申请事件 onebot11.friend_request 中的 flag。"`
	Approve bool   `json:"approve" jsonschema:"填 true 同意好友申请，填 false 拒绝。"`
	Remark  string `json:"remark" jsonschema:"同意时填写新好友的备注名，无备注填空字符串。拒绝时此项无效，填空字符串。"`
}

// SetGroupAddRequestParams 指定加群申请或邀请的处理方式。
type SetGroupAddRequestParams struct {
	Flag    string `json:"flag" jsonschema:"原样填写加群申请或邀请事件 onebot11.group_request 中的 flag。"`
	SubType string `json:"sub_type" jsonschema:"照填同一请求事件的 sub_type，add 表示用户申请入群，invite 表示邀请机器人入群。"`
	Approve bool   `json:"approve" jsonschema:"填 true 同意申请或接受邀请，填 false 拒绝。"`
	Reason  string `json:"reason" jsonschema:"仅拒绝时有效，填写拒绝理由。同意或无理由时填空字符串。"`
}

// GetStrangerInfoParams 保存 get_stranger_info 的参数，数字 ID 采用十进制字符串。
type GetStrangerInfoParams struct {
	UserID  string `json:"user_id" jsonschema:"取消息或请求事件中的目标用户 QQ 号，填十进制字符串。"`
	NoCache bool   `json:"no_cache" jsonschema:"填 true 跳过平台缓存，填 false 允许使用缓存。"`
}

// GetFriendListParams 请求当前账号的好友列表，无附加参数。
type GetFriendListParams struct {
}

// GetGroupListParams 请求当前账号的群列表，无附加参数。
type GetGroupListParams struct {
}

// SendLikeParams 保存 send_like 的参数，数字 ID 采用十进制字符串。
type SendLikeParams struct {
	UserID string `json:"user_id" jsonschema:"取好友列表或消息事件中的目标用户 QQ 号，填十进制字符串。"`
	Times  int64  `json:"times" jsonschema:"本次给对方资料卡点赞的次数，点一次填 1。按 OneBot 11 规范，每位好友每天最多 10 次。"`
}

// GetGroupFileURLParams 指定群文件及可选业务编号，会话由 Core 注入。
type GetGroupFileURLParams struct {
	FileID string `json:"file_id" jsonschema:"原样填写当前群文件消息段的 file_id，或群文件上传通知中的 file.id。"`
	BusID  *int64 `json:"busid,omitempty" jsonschema:"同一群文件的业务编号，照填文件消息段的 busid 或上传通知的 file.busid。原值为 0 时填 0，未提供时省略。"`
}

// GetPrivateFileURLParams 指定私聊文件及可选哈希，会话由 Core 注入。
type GetPrivateFileURLParams struct {
	FileID   string `json:"file_id" jsonschema:"原样填写当前私聊文件消息段中的 file_id。"`
	FileHash string `json:"file_hash,omitempty" jsonschema:"照填同一私聊文件消息段中的 file_hash，未提供时省略或填空字符串。"`
}

// FileURL 保存协议端提供的文件下载地址。
type FileURL struct {
	URL string `json:"url"`
}
