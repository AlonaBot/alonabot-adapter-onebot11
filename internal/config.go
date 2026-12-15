package onebot11

import (
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
)

// Config 声明实例连接与媒体交付配置。
type Config struct {
	Mode         string          `json:"mode,omitempty"`           // forward 或 reverse；空值沿用 forward。
	WSURL        string          `json:"ws_url,omitempty"`         // 正向连接的 ws/wss 端点，可含凭证。
	AccessToken  string          `json:"access_token,omitempty"`   // 反向模式必填，正向模式可选。
	SelfID       string          `json:"self_id,omitempty"`        // 反向模式预绑定的十进制账号 ID。
	MediaURLBase string          `json:"media_url_base,omitempty"` // 平台可访问的 Core 媒体入口；空值交给 Core 选取。
	MediaDir     *MediaDirectory `json:"media_dir,omitempty"`      // nil 时经 Core 签发媒体 URL；配置后经共享目录交付。
}

// MediaDirectory 映射 Adapter 与协议端可见的同一共享目录。
type MediaDirectory struct {
	Local  string `json:"local"`  // Adapter 写临时媒体的本地目录，由发送操作负责删除。
	Remote string `json:"remote"` // 空值沿用 Local。
}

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

// parseConfig 校验连接配置并生成只用于日志和错误的脱敏表示。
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

// invalidField 仅返回无效配置的字段名，避免暴露原始输入。
func invalidField(name string) error {
	return &sdk.Error{Code: errcode.InvalidArgument, Message: name}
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
