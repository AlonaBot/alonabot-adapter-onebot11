package action

import (
	"context"
	"encoding/json"
	"strings"

	sdkaction "github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

const (
	getGroupNotice    = "_get_group_notice"
	sendGroupNotice   = "_send_group_notice"
	deleteGroupNotice = "_del_group_notice"
)

// content 将群内容动作绑定到当前会话，只接受已复核连接的同步回执。
func content[I adapter.Instance, P, R any](runtime Runtime[I], def sdkaction.ChatDefinition[P, R]) adapter.ActionBinding[I] {
	return def.HandleResult(func(i I, ctx context.Context, target adapter.ChatTarget, p P) (*sdkaction.Result[R], error) {
		raw, failure := runtime.groupContent(i, ctx, target.SID, def.LocalName(), p)
		return response[R](raw, failure)
	})
}

// groupContent 只向实现端传入动作需要的字段，精华操作不能让调用者另行指定群号或消息序号。
func (r Runtime[I]) groupContent(i I, ctx context.Context, to, endpoint string, params any) (json.RawMessage, *errcode.Error) {
	// 1. 以可信群会话构造请求，公告动作使用扩展接口名。
	args := make(map[string]any)
	if _, failure := Group(r.InstanceID(i), to, endpoint, args); failure != nil {
		return nil, failure
	}
	switch p := params.(type) {
	case obaction.EssenceMessageParams:
		id, failure := parseMessageID(p.MessageID)
		if failure != nil {
			return nil, failure
		}
		args = map[string]any{"message_id": id}
	case obaction.GetGroupNoticeParams:
		endpoint = getGroupNotice
	case obaction.SendGroupNoticeParams:
		if strings.TrimSpace(p.Content) == "" {
			return nil, errcode.InvalidArgument.New("empty group notice content")
		}
		endpoint = sendGroupNotice
		args["content"] = p.Content
		// 两端默认值不同：不引导改名片，不弹窗，不要求确认。
		args["is_show_edit_card"], args["tip_window_type"], args["confirm_required"] = 0, 1, 0
	case obaction.DeleteGroupNoticeParams:
		if strings.TrimSpace(p.NoticeID) == "" {
			return nil, errcode.InvalidArgument.New("empty onebot notice_id")
		}
		endpoint = deleteGroupNotice
		args["notice_id"] = p.NoticeID
	}

	// 2. 在同一条连接上确认原消息归属和执行动作，拒绝无法通过 get_msg 核验的临时精华编号。
	call, failure := r.Sync(i)
	if failure != nil {
		return nil, failure
	}
	if p, ok := params.(obaction.EssenceMessageParams); ok {
		location, err := call(ctx, "get_msg", args)
		if err != nil {
			return nil, protocol.MapError(err)
		}
		if err := protocol.VerifyMessageTarget(location, p.MessageID, to, r.AccountID(i)); err != nil {
			return nil, errcode.FailedPrecondition.New("cannot verify onebot message belongs to the current group")
		}
	}

	// 3. 平台错误优先，保留可读的失败数据，不重发写操作。
	raw, err := call(ctx, endpoint, args)
	if err != nil {
		return raw, protocol.MapError(err)
	}
	return checkContent(endpoint, raw)
}

// checkContent 区分空列表与缺失结果，写操作允许显式 null 或实现端明确的成功标志。
func checkContent(endpoint string, raw json.RawMessage) (json.RawMessage, *errcode.Error) {
	switch endpoint {
	case obaction.GetEssenceMessageListDef.LocalName():
		var list []obaction.EssenceMessage
		if json.Unmarshal(raw, &list) != nil || list == nil {
			return nil, errcode.Unavailable.New("invalid onebot essence list")
		}
	case getGroupNotice:
		var list []obaction.GroupNotice
		if json.Unmarshal(raw, &list) != nil || list == nil {
			return nil, errcode.Unavailable.New("invalid onebot group notice list")
		}
	default:
		if string(raw) == "null" {
			return raw, nil
		}
		var ack obaction.Receipt
		if json.Unmarshal(raw, &ack) != nil || ack.Result == nil {
			return nil, errcode.Unavailable.New("unconfirmed onebot group content operation")
		}
		if !*ack.Result {
			return raw, errcode.FailedPrecondition.New("onebot group content operation failed")
		}
	}
	return raw, nil
}
