package onebot11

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
