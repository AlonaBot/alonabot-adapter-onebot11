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
	if err := call(ctx, endpoint, args, &result); err != nil {
		return result.Raw, protocol.MapError(err)
	}

	// 2. 荣誉响应包含群号；禁言名单只投影两端共有的公开字段。
	if !honor {
		return mutedMembers(result.Raw)
	}
	var data obaction.GroupHonor
	if err := json.Unmarshal(result.Raw, &data); err != nil {
		return nil, protocol.MapError(err)
	}
	groupID, err := args["group_id"].(json.Number).Int64()
	if err != nil || data.GroupID != groupID {
		return nil, errcode.Unavailable.New("unexpected onebot group honor target")
	}
	if data.CurrentTalkative != nil && *data.CurrentTalkative == (obaction.HonorMember{}) {
		data.CurrentTalkative = nil
	}
	raw, err := json.Marshal(data)
	return raw, protocol.MapError(err)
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
