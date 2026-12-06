// Package event 发布 OneBot 扩展事件与类型化载荷。
//
// [Poke]、[GroupBan] 等订阅入口将平台通知交给 SDK Handler；载荷保留 OneBot 字段名，
// 账号、会话与操作者由 Adapter 填入标准事件。
package event

import (
	eventapi "github.com/AlonaBot/AlonaBot/sdk/event"
)

// Empty 表示平台没有附加字段的通知。
type Empty struct{}

// Target 保存被戳或运气王的号码。
type Target struct {
	TargetID string `json:"target_id"`
}

// HonorPayload 保存荣誉类别。
type HonorPayload struct {
	HonorType string `json:"honor_type"`
}

// AdminPayload 保存管理员变动。
type AdminPayload struct {
	SubType string `json:"sub_type"`
	UserID  string `json:"user_id"`
}

// BanPayload 保存禁言变动。
type BanPayload struct {
	SubType  string `json:"sub_type"`
	UserID   string `json:"user_id"`
	Duration int64  `json:"duration"` // 单位秒；0 表示解除禁言。
}

// UploadedFile 保存群文件元数据。
type UploadedFile struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Size  uint64 `json:"size"`  // 文件字节数。
	BusID int64  `json:"busid"` // 实现端的文件业务编号，下载时原样传回。
}

// UploadPayload 保存群文件上传通知。
type UploadPayload struct {
	File UploadedFile `json:"file"`
}

// FriendRequestPayload 保存好友审批所需的 flag。
type FriendRequestPayload struct {
	Comment string `json:"comment"`
	Flag    string `json:"flag"`
}

// GroupRequestPayload 保存入群审批类型和 flag。
type GroupRequestPayload struct {
	SubType string `json:"sub_type"`
	Comment string `json:"comment"`
	Flag    string `json:"flag"`
}

// InputStatusPayload 保存实现端上报的输入状态。
type InputStatusPayload struct {
	StatusText string `json:"status_text"` // 实现端提供的展示文本。
	EventType  int64  `json:"event_type"`  // 实现端定义的状态编号。
}

// GenericPayload 保留未知通知或请求的完整 JSON 原文字符串。
type GenericPayload struct {
	Raw string `json:"raw"`
}

var (
	// PokeDefinition 定义戳一戳。
	PokeDefinition = eventapi.Define[Target]("onebot11.poke", 1)
	// Poke 订阅戳一戳。
	Poke = PokeDefinition.Subscription()

	// LuckyKingDefinition 定义运气王。
	LuckyKingDefinition = eventapi.Define[Target]("onebot11.lucky_king", 1)
	// LuckyKing 订阅运气王。
	LuckyKing = LuckyKingDefinition.Subscription()

	// HonorDefinition 定义荣誉变化。
	HonorDefinition = eventapi.Define[HonorPayload]("onebot11.honor", 1)
	// Honor 订阅荣誉变化。
	Honor = HonorDefinition.Subscription()

	// GroupAdminDefinition 定义管理员变化。
	GroupAdminDefinition = eventapi.Define[AdminPayload]("onebot11.group_admin", 1)
	// GroupAdmin 订阅管理员变化。
	GroupAdmin = GroupAdminDefinition.Subscription()

	// GroupBanDefinition 定义禁言变化。
	GroupBanDefinition = eventapi.Define[BanPayload]("onebot11.group_ban", 1)
	// GroupBan 订阅禁言变化。
	GroupBan = GroupBanDefinition.Subscription()

	// GroupUploadDefinition 定义群文件上传。
	GroupUploadDefinition = eventapi.Define[UploadPayload]("onebot11.group_upload", 1)
	// GroupUpload 订阅群文件上传。
	GroupUpload = GroupUploadDefinition.Subscription()

	// FriendAddDefinition 定义新增好友。
	FriendAddDefinition = eventapi.Define[Empty]("onebot11.friend_add", 1)
	// FriendAdd 订阅新增好友。
	FriendAdd = FriendAddDefinition.Subscription()

	// FriendRequestDefinition 定义好友申请。
	FriendRequestDefinition = eventapi.Define[FriendRequestPayload]("onebot11.friend_request", 1)
	// FriendRequest 订阅好友申请。
	FriendRequest = FriendRequestDefinition.Subscription()

	// GroupRequestDefinition 定义入群申请。
	GroupRequestDefinition = eventapi.Define[GroupRequestPayload]("onebot11.group_request", 1)
	// GroupRequest 订阅入群申请。
	GroupRequest = GroupRequestDefinition.Subscription()

	// InputStatusDefinition 定义输入状态。
	InputStatusDefinition = eventapi.Define[InputStatusPayload]("onebot11.input_status", 1)
	// InputStatus 订阅输入状态。
	InputStatus = InputStatusDefinition.Subscription()

	// NoticeDefinition 定义未知通知。
	NoticeDefinition = eventapi.Define[GenericPayload]("onebot11.notice", 1)
	// Notice 订阅未知通知。
	Notice = NoticeDefinition.Subscription()

	// RequestDefinition 定义未知请求。
	RequestDefinition = eventapi.Define[GenericPayload]("onebot11.request", 1)
	// Request 订阅未知请求。
	Request = RequestDefinition.Subscription()
)
