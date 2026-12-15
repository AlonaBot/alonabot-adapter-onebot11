// Package binding 提供公开动作共用的类型化绑定、可信会话目标与平台调用依赖。
package binding

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// SynchronousCall 在同一已复核连接执行请求，返回明确的同步回执以及不可重试的失败。
type SynchronousCall func(context.Context, string, any) (json.RawMessage, error)

// Runtime 提供从已绑定实例读取身份和执行平台调用的入口。
type Runtime[I adapter.Instance] struct {
	InstanceID func(I) string
	AccountID  func(I) string
	Call       func(I, context.Context, string, any, any) error // 执行普通平台动作，按原语义接受异步回执。
	Sync       func(I) (SynchronousCall, *errcode.Error)        // 为同一动作固定连接，后续调用不能迁移或重试。
}

// Policy 以可信的会话为准填充平台参数，返回实际平台动作名。
type Policy func(instanceID, to, endpoint string, params map[string]any) (string, *errcode.Error)

// Bind 登记通用调用方式的类型化动作，把目标策略与声明绑定在同一个入口。
func Bind[P, R any, I adapter.Instance](runtime Runtime[I], name string, scope action.Scope, policy Policy) adapter.ActionBinding[I] {
	definition := action.Action[P, R](protocol.AdapterID+"."+name, 1, scope)
	return adapter.HandleAction(definition, func(i I, ctx context.Context, to string, params P) (*adapter.ActionResult[R], *errcode.Error) {
		raw, err := definition.EncodeParams(params)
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
		endpoint, failure := policy(runtime.InstanceID(i), to, name, args)
		if failure != nil {
			return nil, failure
		}

		// 平台可以同时返回原始数据与失败。例如失败响应仍可携带原因。
		var result json.RawMessage
		failure = protocol.MapError(runtime.Call(i, ctx, endpoint, args, &result))
		if len(result) == 0 {
			return nil, failure
		}
		return &adapter.ActionResult[R]{Raw: result}, failure
	})
}
