package action

import (
	"bytes"
	"context"
	"encoding/json"
	"strconv"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// Call 执行普通平台动作，按连接语义接受异步回执。
type Call func(context.Context, string, any, any) error

// SynchronousCall 使用同一条已复核连接执行平台动作，只接受同步回执。
type SynchronousCall func(context.Context, string, any) (json.RawMessage, error)

// Policy 以可信的会话为准填充平台参数，返回实际平台动作名。
type Policy func(instanceID, to, endpoint string, params map[string]any) (string, *errcode.Error)

// dispatch 使用当前会话校验平台动作并派发，保留返回的原始 JSON 和错误。
func dispatch(ctx context.Context, instanceID, to, endpoint string, params any, call Call, policy Policy) (json.RawMessage, *errcode.Error) {
	raw, err := json.Marshal(params)
	if err != nil {
		return nil, protocol.MapError(err)
	}

	// 解码保留数字原文，再由可信会话覆盖客户端提交的目标字段。
	var args map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&args); err != nil {
		return nil, protocol.MapError(err)
	}
	endpoint, failure := policy(instanceID, to, endpoint, args)
	if failure != nil {
		return nil, failure
	}

	if history, ok := params.(obaction.GetGroupMessageHistoryParams); ok {
		if history.MessageID != "" {
			id, failure := parseMessageID(history.MessageID)
			if failure != nil {
				return nil, failure
			}
			// NapCat 从 message_seq 读取消息 ID，Lagrange.OneBot 和 SnowLuma 从 message_id 读取同一 ID。
			args["message_id"], args["message_seq"] = id, id
		}
		return groupHistory(ctx, to, endpoint, args, call)
	}

	switch endpoint {
	case obaction.GetGroupShutListDef.LocalName(), obaction.GetGroupHonorInfoDef.LocalName():
		return groupMembers(ctx, endpoint, args, call)
	}
	if protocol.IsGroupFileAction(endpoint) {
		return groupFiles(ctx, endpoint, args, call)
	}

	// 平台可以同时返回原始数据与失败。例如失败响应仍可携带原因。
	var result json.RawMessage
	failure = protocol.MapError(call(ctx, endpoint, args, &result))
	return result, failure
}

// parseMessageID 校验有符号十进制消息 ID，保留平台返回的负数。
func parseMessageID(value string) (int64, *errcode.Error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || strconv.FormatInt(id, 10) != value {
		return 0, errcode.InvalidArgument.New("invalid onebot message_id")
	}
	return id, nil
}
