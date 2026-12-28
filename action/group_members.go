package action

import "encoding/json"

// GetGroupShutListParams 仅查询当前群，不接受外部群号。
type GetGroupShutListParams struct{}

// MutedMember 保留实现端报告的禁言用户和到期时间，不包含登录账号的本地备注。
type MutedMember struct {
	UserID     int64  `json:"user_id"`
	Nickname   string `json:"nickname"`
	ShutUpTime int64  `json:"shut_up_time"` // Unix 秒。
}

// GetGroupHonorInfoParams 指定群荣誉分类，留空查询全部。
type GetGroupHonorInfoParams struct {
	Type string `json:"type,omitempty" jsonschema:"all、talkative、performer、legend、strong_newbie 或 emotion。"`
}

// GroupHonor 保留平台返回的分类，空列表不代表平台一定提供该荣誉。
type GroupHonor struct {
	GroupID          int64         `json:"group_id"`
	CurrentTalkative *HonorMember  `json:"current_talkative"`
	TalkativeList    []HonorMember `json:"talkative_list"`
	PerformerList    []HonorMember `json:"performer_list"`
	LegendList       []HonorMember `json:"legend_list"`
	StrongNewbieList []HonorMember `json:"strong_newbie_list"`
	EmotionList      []HonorMember `json:"emotion_list"`
}

// HonorMember 兼容数字和十进制字符串形式的成员编号，未提供编号时为零值。
type HonorMember struct {
	UserID      json.Number `json:"user_id,omitempty"`
	Nickname    string      `json:"nickname,omitempty"`
	Avatar      string      `json:"avatar,omitempty"`
	Description string      `json:"description,omitempty"`
	DayCount    int         `json:"day_count,omitempty"`
}
