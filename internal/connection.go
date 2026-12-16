package onebot11

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/coder/websocket"
)

const loginInfoAction = "get_login_info"

// dial 使用配置凭证连接平台；握手错误脱敏，取消仍保留原始错误匹配关系。
func (c *connectionConfig) dial(ctx context.Context) (*websocket.Conn, error) {
	// 1. 凭证只交给当前端点，重定向返回响应供握手报告失败。
	headers := make(http.Header)
	if c.accessToken != "" {
		headers.Set("Authorization", "Bearer "+c.accessToken)
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	// 2. 建立 WebSocket，取消保留错误链判断，认证失败单独返回权限错误。
	conn, response, err := websocket.Dial(ctx, c.wsURL, &websocket.DialOptions{HTTPHeader: headers, HTTPClient: client})
	if err != nil {
		if ctx.Err() != nil {
			return nil, c.safeError(err)
		}

		code := errcode.Unavailable
		if response != nil && (response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden) {
			code = errcode.PermissionDenied
		}
		return nil, &sdk.Error{Code: code, Message: c.safeError(err).Error()}
	}

	conn.SetReadLimit(-1) // 上报大小由平台决定，此处只限制队列条数。
	return conn, nil
}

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
		return &sdk.Error{Code: errcode.Unavailable, Message: "onebot connection is closed"}
	}
	i.nextEcho++
	call := current.wire.RegisterLocked(i.nextEcho)
	i.mu.Unlock()
	return call(ctx, action, params, result)
}

// readConnection 先分流 echo 响应，再将业务上报排队；退出时使该连接的在途调用失败。
func (i *instance) readConnection(source *receiveConnection) (readError error) {
	conn := source.wire.Conn
	defer func() {
		if err := conn.CloseNow(); err != nil {
			slog.Debug("onebot websocket read cleanup failed", "adapter_instance_id", i.id, "error", i.config.safeError(err))
		}
	}()
	defer func() { i.disconnect(source, readError) }()
	for {
		_, raw, err := conn.Read(i.receiveCtx)
		if err != nil {
			if i.receiveCtx.Err() == nil {
				slog.Warn("onebot websocket read failed", "adapter_instance_id", i.id, "error", i.config.safeError(err))
			}
			return err
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			slog.Warn("onebot frame skipped: malformed JSON", "adapter_instance_id", i.id, "error", i.config.safeError(err))
			continue
		}
		if fields == nil {
			slog.Warn("onebot frame skipped: malformed JSON", "adapter_instance_id", i.id, "error", "onebot frame must be a JSON object")
			continue
		}
		if echo, exists := fields["echo"]; exists {
			if err := source.wire.Respond(echo, raw); err != nil {
				slog.Warn("onebot response skipped: invalid echo", "adapter_instance_id", i.id, "error", err)
			}
			continue
		}
		var postType string
		if err := json.Unmarshal(fields["post_type"], &postType); err != nil {
			slog.Warn("onebot frame skipped: malformed post_type", "adapter_instance_id", i.id, "error", i.config.safeError(err))
			continue
		}
		if postType == "meta_event" {
			var meta struct {
				Event   string `json:"meta_event_type"`
				SubType string `json:"sub_type"`
			}
			if err := json.Unmarshal(raw, &meta); err != nil {
				slog.Warn("onebot frame skipped: malformed meta_event", "adapter_instance_id", i.id, "error", i.config.safeError(err))
				continue
			}
			if meta.Event == "lifecycle" && meta.SubType == "connect" {
				slog.Debug("onebot lifecycle connected", "adapter_instance_id", i.id)
			}
			continue
		}
		select { // 上报排队不得阻塞读取 API 响应；队列满时丢弃新上报。
		case i.events <- receivedEvent{raw: raw, source: source}:
		default:
			i.mu.Lock()
			i.dropped++
			dropped := i.dropped
			i.mu.Unlock()
			slog.Warn("onebot event dropped: receive queue is full", "adapter_instance_id", i.id, "dropped", dropped)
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
