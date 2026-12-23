// Package message 发布 OneBot 专有消息片段载荷。
//
// [Face]、[Music] 等构造入口返回 SDK 消息片段；[RawPayload] 保存平台原始 JSON，
// [ForwardRef] 在发送时查询资源并重建转发节点。
package message

import (
	"encoding/json"

	native "github.com/AlonaBot/AlonaBot/contracts/message"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
)

// Empty 表示没有附加字段的片段。
type Empty struct{}

// FacePayload 保存平台表情编号。
type FacePayload struct {
	ID string `json:"id"`
}

// RawPayload 保留平台专有片段的完整 data JSON 字符串，包括实现端扩展字段。
type RawPayload struct {
	Data string `json:"data"` // onebot11.segment 放完整 {type,data} 外壳；其他原始扩展只放 data 对象。
}

// cardText 保存 JSON 或 XML 卡片文本。
type cardText struct {
	Data string `json:"data"`
}

// music 保存音乐平台曲目或自定义音乐字段。
type music struct {
	Type    string `json:"type"` // 曲库名称或 custom；自定义卡片由 URL、Audio、Title 等字段描述。
	ID      string `json:"id,omitempty"`
	URL     string `json:"url,omitempty"`
	Audio   string `json:"audio,omitempty"`
	Title   string `json:"title,omitempty"`
	Content string `json:"content,omitempty"`
	Image   string `json:"image,omitempty"`
}

// share 保存链接分享卡片。
type share struct {
	URL     string `json:"url"`
	Title   string `json:"title"`
	Content string `json:"content,omitempty"`
	Image   string `json:"image,omitempty"`
}

// location 保存经纬度及地点说明。
type location struct {
	Lat     float64 `json:"lat"` // 纬度，单位度。
	Lon     float64 `json:"lon"` // 经度，单位度。
	Title   string  `json:"title,omitempty"`
	Content string  `json:"content,omitempty"`
}

// contact 保存用户或群名片。
type contact struct {
	Type string `json:"type"` // qq 表示用户，group 表示群。
	ID   string `json:"id"`
}

// ForwardRefPayload 保存仅由 OneBot 展开的资源 ID。
type ForwardRefPayload struct {
	ID string `json:"id"`
}

// raw 保留原生字段和数值精度，并沿用公开定义的线上标识。
func raw(name string, value any) msg.Segment {
	definition, _ := RawDefinition(name)
	data, err := json.Marshal(value)
	if err != nil {
		// SDK 保存原序列化错误，让发送者收到真实原因。
		return native.Extension(OneBot11.AdapterID(), definition.Key().Name, definition.Key().Version, value)
	}
	return definition.Segment(RawPayload{Data: string(data)})
}

// Face 构造平台表情。
func Face(id string) msg.Segment { return FaceDef.Segment(FacePayload{ID: id}) }

// AtAll 构造全体提及。
func AtAll() msg.Segment { return AtAllDef.Segment(Empty{}) }

// JSON 构造 JSON 卡片。
func JSON(data string) msg.Segment { return raw("json", cardText{Data: data}) }

// XML 构造 XML 卡片。
func XML(data string) msg.Segment { return raw("xml", cardText{Data: data}) }

// Music 构造曲库分享。
func Music(platform, id string) msg.Segment {
	return raw("music", music{Type: platform, ID: id})
}

// CustomMusic 构造自定义音乐分享，内容和封面可留空。
func CustomMusic(url, audio, title, content, image string) msg.Segment {
	return raw("music", music{Type: "custom", URL: url, Audio: audio, Title: title, Content: content, Image: image})
}

// Share 构造链接分享，内容和图片可留空。
func Share(url, title, content, image string) msg.Segment {
	return raw("share", share{URL: url, Title: title, Content: content, Image: image})
}

// Location 构造位置片段，标题和说明可留空。
func Location(lat, lon float64, title, content string) msg.Segment {
	return raw("location", location{Lat: lat, Lon: lon, Title: title, Content: content})
}

// RPS 构造猜拳片段。
func RPS() msg.Segment { return raw("rps", Empty{}) }

// Dice 构造骰子片段。
func Dice() msg.Segment { return raw("dice", Empty{}) }

// Shake 构造窗口抖动片段。
func Shake() msg.Segment { return raw("shake", Empty{}) }

// Contact 构造用户或群名片。
func Contact(kind, id string) msg.Segment { return raw("contact", contact{Type: kind, ID: id}) }

// ForwardRef 构造平台资源引用，发送时按目标展开并重建。
func ForwardRef(id string) msg.Segment {
	return ForwardRefDef.Segment(ForwardRefPayload{ID: id})
}

// Raw 将原生类型和 data 对象的 JSON 文本封装为 onebot11.segment，保留整数精度。
func Raw(kind, data string) msg.Segment {
	return raw("segment", struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}{Type: kind, Data: json.RawMessage(data)})
}
