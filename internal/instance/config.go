package instance

import (
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/outbound"
)

// Config 声明实例连接与媒体交付配置。
type Config struct {
	Mode         string                   `json:"mode,omitempty"`           // forward 或 reverse；空值沿用 forward。
	WSURL        string                   `json:"ws_url,omitempty"`         // 正向连接的 ws/wss 端点，可含凭证。
	AccessToken  string                   `json:"access_token,omitempty"`   // 反向模式必填，正向模式可选。
	SelfID       string                   `json:"self_id,omitempty"`        // 反向模式预绑定的十进制账号 ID。
	MediaURLBase string                   `json:"media_url_base,omitempty"` // 平台可访问的 Core 媒体入口；空值交给 Core 选取。
	MediaDir     *outbound.MediaDirectory `json:"media_dir,omitempty"`      // nil 时经 Core 签发媒体 URL；配置后经共享目录交付。
}

const (
	forwardMode = "forward"
	reverseMode = "reverse"
)

type connectionConfig struct {
	Config
	client.Endpoint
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

	// 3. 连接与诊断使用同一组已校验的凭证。
	return connectionConfig{Config: config, Endpoint: client.NewEndpoint(endpoint, parsed, token)}, nil
}

// invalidField 仅返回无效配置的字段名，避免暴露原始输入。
func invalidField(name string) error {
	return &sdk.Error{Code: errcode.InvalidArgument, Message: name}
}
