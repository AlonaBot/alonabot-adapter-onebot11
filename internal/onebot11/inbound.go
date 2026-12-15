package onebot11

import (
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/inbound"
)

// receivedEvent 保留待交付的上报和负责身份复核的来源连接。
type receivedEvent struct {
	raw    json.RawMessage
	source *receiveConnection
}

// deliverEvents 在来源连接通过账号复核后按入队顺序交付上报，停止时关闭 deliveryDone。
func (i *instance) deliverEvents() {
	defer close(i.deliveryDone)
	n := inbound.Normalizer{
		InstanceID: i.id,
		Account:    i.Account,
		Call:       i.call,
		GroupTitle: i.groupTitle,
		SafeError:  i.config.safeError,
		Redact:     i.config.redact.Replace,
	}
	for i.receiveCtx.Err() == nil {
		var received receivedEvent
		select { // 等待上报时允许 Stop 立即取消。
		case <-i.receiveCtx.Done():
			return
		case received = <-i.events:
		}
		select { // 上报可以先于登录应答到达，必须等待其所属连接的账号复核。
		case <-i.receiveCtx.Done():
			return
		case <-received.source.checked:
		}
		if !received.source.valid || i.receiveCtx.Err() != nil {
			continue
		}
		event, err := n.Normalize(i.receiveCtx, received.raw)
		if errors.Is(err, inbound.ErrStringMessage) {
			i.fail(errcode.FailedPrecondition, inbound.ErrStringMessage.Error())
			return
		}
		if err != nil {
			slog.Warn("onebot event skipped: malformed payload", "adapter_instance_id", i.id, "error", i.config.safeError(err))
			continue
		}
		if event == nil || i.receiveCtx.Err() != nil {
			continue
		}
		// 等待本条应答后才取下一条；accepted=false 同样继续，OneBot 上报没有重放。
		if _, err := i.core.Deliver(i.receiveCtx, event, nil); err != nil {
			if i.receiveCtx.Err() != nil {
				return
			}
			var public *sdk.Error
			if errors.As(err, &public) && public.Code == errcode.FailedPrecondition {
				i.stopReceive()
				return
			}
			slog.Warn("deliver onebot event failed", "adapter_instance_id", i.id, "error", i.config.safeError(err))
		}
	}
}
