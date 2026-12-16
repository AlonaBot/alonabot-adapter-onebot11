// Package dispatch 共享 OneBot 动作的参数编码、可信会话策略与平台调用。
package dispatch

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// Call 执行普通平台动作，按连接语义接受异步回执。
type Call func(context.Context, string, any, any) error

// SynchronousCall 使用同一条已复核连接执行平台动作，只接受同步回执。
type SynchronousCall func(context.Context, string, any) (json.RawMessage, error)

// Policy 以可信的会话为准填充平台参数，返回实际平台动作名。
type Policy func(instanceID, to, endpoint string, params map[string]any) (string, *errcode.Error)

// Execute 使用当前会话校验平台动作并派发，保留返回的原始 JSON 和错误。
func Execute(ctx context.Context, instanceID, to, endpoint string, params any, call Call, policy Policy) (json.RawMessage, *errcode.Error) {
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

	// 平台可以同时返回原始数据与失败。例如失败响应仍可携带原因。
	var result json.RawMessage
	failure = protocol.MapError(call(ctx, endpoint, args, &result))
	return result, failure
}
