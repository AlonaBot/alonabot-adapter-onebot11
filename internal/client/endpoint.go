package client

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/coder/websocket"
)

// Endpoint 保存握手凭证与对应的脱敏规则。
type Endpoint struct {
	wsURL       string // 仅连接使用，含凭证的原始地址。
	accessToken string
	SafeURL     string            // 诊断可见地址，已移除用户信息与查询参数。
	Redact      *strings.Replacer // 配置解析后只读，清除错误中的凭证及其转义表示。
}

// NewEndpoint 从已校验的地址和令牌生成握手参数与诊断地址。
func NewEndpoint(endpoint string, parsed *url.URL, token string) Endpoint {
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
	return Endpoint{wsURL: endpoint, accessToken: token, SafeURL: safeURL, Redact: strings.NewReplacer(replacements...)}
}

// Dial 使用配置凭证连接平台；握手错误脱敏，取消仍保留原始错误匹配关系。
func (c *Endpoint) Dial(ctx context.Context) (*websocket.Conn, error) {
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
			return nil, c.SafeError(err)
		}

		code := errcode.Unavailable
		if response != nil && (response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden) {
			code = errcode.PermissionDenied
		}
		return nil, &sdk.Error{Code: code, Message: c.SafeError(err).Error()}
	}

	conn.SetReadLimit(-1) // 上报大小由平台决定，此处只限制队列条数。
	return conn, nil
}

// Authorize 校验反向连接的凭证、账号和角色，拒绝时直接写入 HTTP 错误。
func (c *Endpoint) Authorize(w http.ResponseWriter, r *http.Request, accountID string) bool {
	provided := r.Header.Get("Authorization")
	if provided == "" {
		provided = r.URL.Query().Get("access_token")
	} else {
		if !strings.HasPrefix(provided, "Bearer ") {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return false
		}
		provided = strings.TrimPrefix(provided, "Bearer ")
	}
	if subtle.ConstantTimeCompare([]byte(provided), []byte(c.accessToken)) != 1 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return false
	}

	if r.Header.Get("X-Self-ID") != accountID || r.Header.Get("X-Client-Role") != "Universal" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return false
	}
	return true
}

// Accept 升级已通过身份校验的反向连接，并沿用正向连接的读取策略。
func Accept(w http.ResponseWriter, r *http.Request) (*websocket.Conn, error) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(-1)
	return conn, nil
}

// SafeError 保留取消等错误判断，文本先移除 URL 凭证和 access_token。
func (c *Endpoint) SafeError(err error) error {
	message := err.Error()
	var requestError *url.Error
	if errors.As(err, &requestError) {
		// net/http 会先把密码改成 ***；直接替换其带引号的 URL，避免依赖密码表示。
		message = strings.ReplaceAll(message, strconv.Quote(requestError.URL), strconv.Quote(c.SafeURL))
	}
	return &sanitizedError{message: c.Redact.Replace(message), cause: err}
}

type sanitizedError struct {
	message string
	cause   error
}

// Error 返回脱敏后的诊断文本。
func (e *sanitizedError) Error() string { return e.message }

// Is 保留原始错误的匹配关系，供取消和超时判断。
func (e *sanitizedError) Is(target error) bool { return errors.Is(e.cause, target) }
