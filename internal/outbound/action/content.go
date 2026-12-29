package action

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	sdkaction "github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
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
		endpoint = protocol.GetGroupNotice
	case obaction.SendGroupNoticeParams:
		if strings.TrimSpace(p.Content) == "" {
			return nil, errcode.InvalidArgument.New("empty group notice content")
		}
		endpoint = protocol.SendGroupNotice
		args["content"] = p.Content
		// 两端默认值不同：不引导改名片，不弹窗，不要求确认。
		args["is_show_edit_card"], args["tip_window_type"], args["confirm_required"] = 0, 1, 0
	case obaction.DeleteGroupNoticeParams:
		if strings.TrimSpace(p.NoticeID) == "" {
			return nil, errcode.InvalidArgument.New("empty onebot notice_id")
		}
		endpoint = protocol.DeleteGroupNotice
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
	// Core 也会校验随错误返回的数据，不能让非对象回执覆盖平台错误码。
	if protocol.IsGroupContentWrite(endpoint) && len(raw) > 0 && raw[0] != '{' && string(raw) != "null" {
		raw = nil
	}
	raw, failure = checkContent(endpoint, raw)
	if err != nil {
		return raw, protocol.MapError(err)
	}
	return raw, failure
}

// checkContent 检查查询必填字段，写入保留空回执及可供 CallRaw 诊断的对象。
func checkContent(endpoint string, raw json.RawMessage) (json.RawMessage, *errcode.Error) {
	switch endpoint {
	case obaction.GetEssenceMessageListDef.LocalName():
		var list []obaction.EssenceMessage
		if json.Unmarshal(raw, &list) != nil || list == nil || !completeContentRows(raw, false) {
			return nil, errcode.Unavailable.New("invalid onebot essence list")
		}
	case protocol.GetGroupNotice:
		var list []obaction.GroupNotice
		if json.Unmarshal(raw, &list) != nil || list == nil || !completeContentRows(raw, true) {
			return nil, errcode.Unavailable.New("invalid onebot group notice list")
		}
	default:
		if string(raw) == "null" {
			return raw, nil
		}
		if len(raw) == 0 {
			return nil, errcode.Unavailable.New("invalid onebot group content receipt")
		}
		return raw, checkContentReceipt(raw)
	}
	return raw, nil
}

// completeContentRows 区分缺失、null 和合法零值。结构体解码无法区分这三种情况。
func completeContentRows(raw json.RawMessage, notice bool) bool {
	var rows []map[string]json.RawMessage
	if json.Unmarshal(raw, &rows) != nil {
		return false
	}
	present := func(value json.RawMessage) bool {
		return len(value) != 0 && string(value) != "null"
	}
	for _, row := range rows {
		if !present(row["sender_id"]) {
			return false
		}
		if notice {
			var message map[string]json.RawMessage
			if !present(row["notice_id"]) || !present(row["publish_time"]) || json.Unmarshal(row["message"], &message) != nil || !present(message["text"]) {
				return false
			}
			continue
		}
		if !present(row["message_id"]) || !present(row["operator_id"]) {
			return false
		}
		for _, key := range []string{"sender_nick", "sender_time", "operator_nick", "operator_time"} {
			if string(row[key]) == "null" {
				return false
			}
		}
	}
	return true
}

// checkContentReceipt 只解释公告和精华的确认对象。任一明确失败码优先，空对象不能确认成功。
func checkContentReceipt(raw json.RawMessage) *errcode.Error {
	var ack obaction.GroupContentReceipt
	if err := json.Unmarshal(raw, &ack); err != nil {
		return errcode.Unavailable.New("invalid onebot group content receipt")
	}
	if ack.Result == nil && ack.ErrCode == nil {
		return errcode.Unavailable.New("unconfirmed onebot group content operation")
	}
	const rejected = "onebot group content operation failed"
	switch string(ack.Result) {
	case "false":
		return errcode.FailedPrecondition.New(rejected)
	case "true":
		ack.Result = nil // 布尔确认不能覆盖同时提供的 errCode。
	}
	invalid := false
	for _, field := range []json.RawMessage{ack.Result, ack.ErrCode} {
		if field == nil {
			continue
		}
		code, err := strconv.ParseInt(string(field), 10, 64)
		if err != nil {
			invalid = true
		} else if code != 0 {
			return errcode.FailedPrecondition.New(rejected)
		}
	}
	if invalid {
		return errcode.Unavailable.New("invalid onebot group content result")
	}
	return nil
}
