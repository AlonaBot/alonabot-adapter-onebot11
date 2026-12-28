package instance

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
)

const loginInfoAction = "get_login_info"

// call 只在当前连接完成账号复核后发送普通平台请求；请求不会迁移到替代连接。
func (i *instance) call(ctx context.Context, action string, params any, result any) error {
	return i.exchange(ctx, nil, action, params, result)
}

// exchange 登记请求并等待同一连接的 echo；仅登录能指定尚未复核的候选连接。
func (i *instance) exchange(ctx context.Context, source *receiveConnection, action string, params any, result any) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	// 1. 在写出请求前登记 echo，响应先到也能保留在独立的缓冲 channel。
	i.mu.Lock()
	current := i.conn
	if current == nil || i.receiveCtx.Err() != nil || (source != nil && source != current) ||
		(!current.ready && (source == nil || action != loginInfoAction)) {
		i.mu.Unlock()
		return &errcode.Error{Code: errcode.Unavailable, Message: "onebot connection is closed"}
	}
	i.nextEcho++
	call := current.wire.RegisterLocked(i.nextEcho)
	i.mu.Unlock()
	return call(ctx, action, params, result)
}

// readConnection 先分流 echo 响应，再将业务上报排队；退出时使该连接的在途调用失败。
func (i *instance) readConnection(source *receiveConnection) {
	var readError error
	conn := source.wire.Conn
	defer func() {
		if err := conn.CloseNow(); err != nil {
			slog.Debug("onebot websocket read cleanup failed", "adapter_instance_id", i.id, "error", i.config.SafeError(err))
		}
	}()
	defer func() { i.disconnect(source, readError) }()
	for {
		_, raw, err := conn.Read(i.receiveCtx)
		if err != nil {
			if i.receiveCtx.Err() == nil {
				slog.Warn(fmt.Sprintf("OneBot11 %s websocket read failed: %v", i.id, i.config.SafeError(err)), "instance_id", i.id, "error", i.config.SafeError(err))
			}
			readError = err
			return
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			slog.Warn(fmt.Sprintf("OneBot11 %s frame skipped: malformed JSON: %v", i.id, i.config.SafeError(err)), "instance_id", i.id, "error", i.config.SafeError(err))
			continue
		}
		if fields == nil {
			slog.Warn(fmt.Sprintf("OneBot11 %s frame skipped: malformed JSON: %v", i.id, "onebot frame must be a JSON object"), "instance_id", i.id, "error", "onebot frame must be a JSON object")
			continue
		}
		if echo, exists := fields["echo"]; exists {
			if err := source.wire.Respond(echo, raw); err != nil {
				slog.Warn(fmt.Sprintf("OneBot11 %s response skipped: invalid echo: %v", i.id, err), "instance_id", i.id, "error", err)
			}
			continue
		}
		var postType string
		if err := json.Unmarshal(fields["post_type"], &postType); err != nil {
			slog.Warn(fmt.Sprintf("OneBot11 %s frame skipped: malformed post_type: %v", i.id, i.config.SafeError(err)), "instance_id", i.id, "error", i.config.SafeError(err))
			continue
		}
		if postType == "meta_event" {
			var meta struct {
				Event   string `json:"meta_event_type"`
				SubType string `json:"sub_type"`
			}
			if err := json.Unmarshal(raw, &meta); err != nil {
				slog.Warn(fmt.Sprintf("OneBot11 %s frame skipped: malformed meta_event: %v", i.id, i.config.SafeError(err)), "instance_id", i.id, "error", i.config.SafeError(err))
				continue
			}
			if meta.Event == "lifecycle" && meta.SubType == "connect" {
				slog.Debug("onebot lifecycle connected", "adapter_instance_id", i.id)
			}
			continue
		}
		select { // 上报排队不得阻塞读取 API 响应；队列满时丢弃新上报。
		case i.events <- receivedEvent{raw: i.storeInlineMedia(raw), source: source}:
		default:
			i.mu.Lock()
			i.dropped++
			dropped := i.dropped
			i.mu.Unlock()
			slog.Warn(fmt.Sprintf("OneBot11 %s event dropped: receive queue is full (dropped=%v)", i.id, dropped), "instance_id", i.id, "dropped", dropped)
		}
	}
}

// disconnect 清除此连接的在途请求，且仅在它仍占位时释放实例连接槽。
func (i *instance) disconnect(source *receiveConnection, cause error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.conn == source {
		i.conn = nil
	}
	source.ready = false
	source.wire.FailLocked(cause)
}
