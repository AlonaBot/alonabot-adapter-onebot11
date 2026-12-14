package onebot11

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/coder/websocket"
)

const (
	forwardMode = "forward"
	reverseMode = "reverse"
)

type connectionConfig struct {
	Config
	wsURL       string // 仅连接使用，含凭证的原始地址。
	accessToken string
	safeURL     string            // 诊断可见地址，已移除用户信息与查询参数。
	redact      *strings.Replacer // 配置解析后只读，清除错误中的凭证及其转义表示。
}

func parseConfig(raw []byte) (connectionConfig, error) {
	// 1. 在配置边界核对字段类型与模式要求，错误只暴露字段名。
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return connectionConfig{}, invalidField("config")
	}
	stringField := func(name string) (string, error) {
		value, exists := fields[name]
		if !exists {
			return "", nil
		}
		var text *string
		if err := json.Unmarshal(value, &text); err != nil || text == nil {
			return "", invalidField(name)
		}
		return *text, nil
	}
	var config Config
	if err := json.Unmarshal(raw, &config); err != nil {
		return connectionConfig{}, invalidField("config")
	}
	if config.Mode == "" {
		config.Mode = forwardMode
	}
	if config.Mode != forwardMode && config.Mode != reverseMode {
		return connectionConfig{}, invalidField("mode")
	}
	if config.Mode == reverseMode {
		if id, err := strconv.ParseInt(config.SelfID, 10, 64); err != nil || id <= 0 {
			return connectionConfig{}, invalidField("self_id")
		}
	}

	// 2. Core 的 object 配置会补齐空字段；两个路径都为空表示关闭共享目录。
	if config.MediaDir != nil && config.MediaDir.Local == "" && config.MediaDir.Remote == "" {
		config.MediaDir = nil
	}
	if config.MediaDir != nil && config.MediaDir.Remote == "" {
		config.MediaDir.Remote = config.MediaDir.Local
	}
	if config.MediaDir != nil && config.MediaDir.Local == "" {
		return connectionConfig{}, invalidField("media_dir")
	}
	endpoint, err := stringField("ws_url")
	if err != nil {
		return connectionConfig{}, err
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return connectionConfig{}, invalidField("ws_url")
	}
	if config.Mode == forwardMode && (parsed.Hostname() == "" || (parsed.Scheme != "ws" && parsed.Scheme != "wss") || parsed.Fragment != "") {
		return connectionConfig{}, invalidField("ws_url")
	}
	token, err := stringField("access_token")
	if err != nil {
		return connectionConfig{}, err
	}

	if config.Mode == reverseMode && token == "" {
		return connectionConfig{}, invalidField("access_token")
	}

	// 3. URL 的用户信息和查询字符串只供连接使用，诊断路径提前生成脱敏表示。
	clean := *parsed
	clean.User, clean.RawQuery, clean.ForceQuery = nil, "", false
	var replacements []string
	for _, secret := range []string{token, parsed.User.String(), parsed.RawQuery} {
		if secret != "" {
			quoted := strconv.Quote(secret)
			replacements = append(replacements, secret, "<redacted>", url.PathEscape(secret), "<redacted>", url.QueryEscape(secret), "<redacted>", quoted[1:len(quoted)-1], "<redacted>")
		}
	}
	redact := strings.NewReplacer(replacements...)
	safeURL := redact.Replace(clean.String())
	httpURL := *parsed
	if parsed.Scheme == "ws" {
		httpURL.Scheme = "http"
	} else {
		httpURL.Scheme = "https"
	}
	clean.Scheme = httpURL.Scheme
	if endpoint != "" {
		replacements = append([]string{endpoint, safeURL, httpURL.String(), redact.Replace(clean.String())}, replacements...)
	}
	return connectionConfig{Config: config, wsURL: endpoint, accessToken: token, safeURL: safeURL, redact: strings.NewReplacer(replacements...)}, nil
}

func invalidField(name string) error {
	return &sdk.Error{Code: errcode.InvalidArgument, Message: name}
}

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

// safeError 保留取消等错误判断，文本先移除 URL 凭证和 access_token。
func (c *connectionConfig) safeError(err error) error {
	message := err.Error()
	var requestError *url.Error
	if errors.As(err, &requestError) {
		// net/http 会先把密码改成 ***；直接替换其带引号的 URL，避免依赖密码表示。
		message = strings.ReplaceAll(message, strconv.Quote(requestError.URL), strconv.Quote(c.safeURL))
	}
	return &sanitizedError{message: c.redact.Replace(message), cause: err}
}

type sanitizedError struct {
	message string
	cause   error
}

// Error 返回脱敏后的诊断文本。
func (e *sanitizedError) Error() string { return e.message }

// Is 保留原始错误的匹配关系，供取消和超时判断。
func (e *sanitizedError) Is(target error) bool { return errors.Is(e.cause, target) }

type apiResponse struct {
	Status  string          `json:"status"`
	Retcode *int            `json:"retcode"` // nil 表示缺少字段，区别于成功码 0。
	Data    json.RawMessage `json:"data"`
	Message string          `json:"message"`
	Wording string          `json:"wording"`
}

type apiResult struct {
	response apiResponse
	err      error
}

// call 只在当前连接完成账号复核后发送普通平台请求；请求不会迁移到替代连接。
func (i *instance) call(ctx context.Context, action string, params any, result any) error {
	return i.exchange(ctx, nil, action, params, result)
}

// apiCallError 保留请求是否可能写出，发送汇总据此区分拒绝与未知。
type apiCallError struct {
	cause     error
	attempted bool // 请求已进入 WebSocket 写入，写失败也可能被平台接收。
}

// Error 返回原始调用错误文本。
func (e *apiCallError) Error() string { return e.cause.Error() }

// Unwrap 保留原始调用错误，供结果汇总判断取消和平台状态。
func (e *apiCallError) Unwrap() error { return e.cause }

// exchange 登记请求并等待同一连接的 echo；仅登录能指定尚未复核的候选连接。
func (i *instance) exchange(ctx context.Context, source *receiveConnection, action string, params any, result any) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	// 1. 在写出请求前登记 echo，响应先到也能保留在独立的缓冲 channel。
	i.mu.Lock()
	current := i.conn
	if current == nil || i.receiveCtx.Err() != nil || (source == nil && !current.ready) || (source != nil && source != current) {
		i.mu.Unlock()
		return &sdk.Error{Code: errcode.Unavailable, Message: "onebot connection is closed"}
	}
	source = current
	i.nextEcho++
	echo := strconv.FormatUint(i.nextEcho, 10)
	response := make(chan apiResult, 1)
	source.pending[echo] = response
	i.mu.Unlock()
	defer func() {
		i.mu.Lock()
		delete(source.pending, echo)
		i.mu.Unlock()
	}()

	request := struct {
		Action string `json:"action"`
		Params any    `json:"params,omitempty"`
		Echo   string `json:"echo"`
	}{action, params, echo}
	raw, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("encode onebot request: %w", i.config.safeError(err))
	}
	if err := source.conn.Write(ctx, websocket.MessageText, raw); err != nil {
		if ctx.Err() != nil {
			return &apiCallError{cause: ctx.Err(), attempted: true}
		}
		return &apiCallError{cause: &sdk.Error{Code: errcode.Unavailable, Message: i.config.safeError(err).Error()}, attempted: true}
	}

	// 2. ctx 仅限制本次调用；等待应答期间不会暂停读取其他响应或上报。
	select {
	case <-ctx.Done():
		return &apiCallError{cause: ctx.Err(), attempted: true}
	case received := <-response:
		if ctx.Err() != nil {
			return &apiCallError{cause: ctx.Err(), attempted: true}
		}
		if received.err != nil {
			return &apiCallError{cause: received.err, attempted: true}
		}
		if received.response.Retcode == nil {
			return &apiCallError{cause: errcode.Unavailable.New("onebot response has no retcode"), attempted: true}
		}
		if received.response.Status != "failed" && received.response.Status != "ok" && received.response.Status != "async" {
			return &apiCallError{cause: errcode.Unavailable.New("invalid onebot response status " + i.config.redact.Replace(received.response.Status)), attempted: true}
		}
		if (received.response.Status != "ok" && received.response.Status != "async") || (*received.response.Retcode != 0 && received.response.Status != "async") {
			message := fmt.Sprintf("onebot API %s returned status %q retcode %d", action, received.response.Status, *received.response.Retcode) + " " + received.response.Message + " " + received.response.Wording
			if result != nil {
				if err := json.Unmarshal(received.response.Data, result); err != nil {
					return errors.Join(&sdk.Error{Code: errcode.FailedPrecondition, Message: i.config.redact.Replace(message)}, fmt.Errorf("decode failed API data: %w", i.config.safeError(err)))
				}
			}
			return &sdk.Error{Code: errcode.FailedPrecondition, Message: i.config.redact.Replace(message)}
		}

		// 3. 异步发送没有可用消息 ID；动作仍须保留平台 data，包括 null。
		if result == nil {
			return nil
		}
		if received.response.Status == "async" {
			if _, raw := result.(*json.RawMessage); !raw {
				return nil
			}
		}
		if err := json.Unmarshal(received.response.Data, result); err != nil {
			return &apiCallError{cause: fmt.Errorf("decode onebot %s data: %w", action, i.config.safeError(err)), attempted: true}
		}
		return nil
	}
}

// readConnection 先分流 echo 响应，再将业务上报排队；退出时使该连接的在途调用失败。
func (i *instance) readConnection(source *receiveConnection) (readError error) {
	conn := source.conn
	defer conn.CloseNow()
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
			i.respond(source, echo, raw)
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
			i.dropped++
			slog.Warn("onebot event dropped: receive queue is full", "adapter_instance_id", i.id, "dropped", i.dropped)
		}
	}
}

// respond 仅匹配该连接的 echo；过期或重复的响应不会送到调用方。
func (i *instance) respond(source *receiveConnection, rawEcho, raw json.RawMessage) {
	var echo string
	if err := json.Unmarshal(rawEcho, &echo); err != nil {
		slog.Warn("onebot response skipped: invalid echo", "adapter_instance_id", i.id, "error", i.config.safeError(err))
		return
	}
	var result apiResult
	if err := json.Unmarshal(raw, &result.response); err != nil {
		result.err = &sdk.Error{Code: errcode.Unavailable, Message: i.config.safeError(err).Error()}
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if response, exists := source.pending[echo]; exists {
		delete(source.pending, echo)
		response <- result // 单次发送到容量为 1 的 channel；等待者超时也不会阻塞读循环。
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
	for echo, response := range source.pending {
		response <- apiResult{err: &sdk.Error{Code: errcode.Unavailable, Message: i.config.safeError(cause).Error()}}
		delete(source.pending, echo)
	}
}
