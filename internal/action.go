package onebot11

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/transport"
)

// registerActions 将实例身份和平台调用能力交给公开动作注册器。
func registerActions(registry *adapter.Registry[*instance]) {
	actions.Register(registry, actions.Runtime[*instance]{
		InstanceID: func(i *instance) string { return i.id },
		AccountID:  func(i *instance) string { return i.account.ID },
		Call:       (*instance).call,
		Sync:       (*instance).fixedActionCall,
	})
}

// fixedActionCall 固定表情操作用的连接，避免重连后拿旧消息 ID 请求新连接。
func (i *instance) fixedActionCall() (dispatch.SynchronousCall, *errcode.Error) {
	i.mu.Lock()
	source := i.conn
	i.mu.Unlock()
	if source == nil {
		return nil, errcode.Unavailable.New("onebot connection is closed")
	}
	return func(ctx context.Context, endpoint string, params any) (json.RawMessage, error) {
		var result transport.SynchronousData
		err := i.exchange(ctx, source, endpoint, params, &result)
		return result.Raw, err
	}, nil
}
