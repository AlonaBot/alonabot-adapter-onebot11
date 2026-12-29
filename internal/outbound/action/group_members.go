package action

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// groupMembers 只接受同步查询结果，不把缺失的名单当作无人被禁言。
func groupMembers(ctx context.Context, endpoint string, args map[string]any, call Call) (json.RawMessage, *errcode.Error) {
	// 1. 不依赖不同实现端的默认荣誉类别。
	honor := endpoint == obaction.GetGroupHonorInfoDef.LocalName()
	if honor {
		switch args["type"] {
		case nil:
			args["type"] = "all"
		case "all", "talkative", "performer", "legend", "strong_newbie", "emotion":
		default:
			return nil, errcode.InvalidArgument.New("invalid onebot group honor type")
		}
	}
	var result client.SynchronousData
	err := call(ctx, endpoint, args, &result)

	// 2. 失败时也只返回符合动作声明的部分结果，避免 Core 校验原始错误数据时覆盖平台错误码。
	var raw json.RawMessage
	var failure *errcode.Error
	if honor {
		raw, failure = groupHonor(result.Raw, args["group_id"].(json.Number))
	} else {
		raw, failure = mutedMembers(result.Raw)
	}
	if err != nil {
		return raw, protocol.MapError(err)
	}
	return raw, failure
}

// groupHonor 核对返回的群号和成员编号，把空龙王对象规范为 null。
func groupHonor(raw json.RawMessage, group json.Number) (json.RawMessage, *errcode.Error) {
	var data obaction.GroupHonor
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, errcode.Unavailable.New("invalid onebot group honor response")
	}
	groupID, err := group.Int64()
	if err != nil || data.GroupID != groupID {
		return nil, errcode.Unavailable.New("unexpected onebot group honor target")
	}
	if !validHonorIDs(&data) {
		return nil, errcode.Unavailable.New("invalid onebot group honor user ID")
	}
	if data.CurrentTalkative != nil && *data.CurrentTalkative == (obaction.HonorMember{}) {
		data.CurrentTalkative = nil
	}
	normalized, err := json.Marshal(data)
	return normalized, protocol.MapError(err)
}

// validHonorIDs 允许实现端省略成员编号或返回 null；提供的编号必须是正整数。
func validHonorIDs(honor *obaction.GroupHonor) bool {
	valid := func(id json.Number) bool {
		if id == "" {
			return true
		}
		n, err := id.Int64()
		return err == nil && n > 0
	}
	if honor.CurrentTalkative != nil && !valid(honor.CurrentTalkative.UserID) {
		return false
	}
	for _, list := range [][]obaction.HonorMember{honor.TalkativeList, honor.PerformerList, honor.LegendList, honor.StrongNewbieList, honor.EmotionList} {
		for _, member := range list {
			if !valid(member.UserID) {
				return false
			}
		}
	}
	return true
}

// mutedMembers 兼容 NapCat 的原生成员字段和 SnowLuma 的 OneBot 字段，保留编号精度。
func mutedMembers(raw json.RawMessage) (json.RawMessage, *errcode.Error) {
	var rows []struct {
		UserID     json.Number `json:"user_id"`
		Nickname   string      `json:"nickname"`
		Until      *int64      `json:"shut_up_time"`
		UIN        json.Number `json:"uin"`
		Nick       string      `json:"nick"`
		ShutUpTime *int64      `json:"shutUpTime"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil || rows == nil {
		return nil, errcode.Unavailable.New("invalid onebot mute list")
	}
	members := make([]obaction.MutedMember, 0, len(rows))
	for _, row := range rows {
		if row.UserID == "" {
			row.UserID, row.Nickname, row.Until = row.UIN, row.Nick, row.ShutUpTime
		}
		id, err := row.UserID.Int64()
		if err != nil || id <= 0 || row.Until == nil || (row.UIN != "" && row.UserID != row.UIN) {
			return nil, errcode.Unavailable.New("invalid onebot muted member")
		}
		members = append(members, obaction.MutedMember{UserID: id, Nickname: row.Nickname, ShutUpTime: *row.Until})
	}
	data, err := json.Marshal(members)
	return data, protocol.MapError(err)
}
