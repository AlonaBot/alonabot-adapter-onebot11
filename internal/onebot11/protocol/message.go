// Package protocol 维护 OneBot 11 与 SDK 之间的纯数据转换。
package protocol

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	urlpkg "net/url"
	"strconv"

	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	segmentpkg "github.com/AlonaBot/alonabot-adapter-onebot11/segment"
)

// AdapterID 标识 OneBot 11 平台。
const AdapterID = "onebot11"

// Segment 保存平台消息片段的类型和原始数据。
type Segment struct {
	Type string `json:"type"`
	Data any    `json:"data"` // 字段表或 json.RawMessage；原始载荷保留扩展字段与数字精度。
}

// FileTokenPrefix 标记需要回查平台的文件描述符。
const FileTokenPrefix = "onebot-file:"

// PlatformFile 将来源会话与实现端文件元数据留在 Core 登记的私有描述符中。
type PlatformFile struct {
	Session string // 生成描述符时的来源会话，下载 API 据此补齐 group_id 或 user_id。
	ID      string
	Data    map[string]json.RawMessage // 保留原始文件元数据，取件时传回 busid 和 file_hash。
}

// RawSegment 判断片段名称能否直接对应同名扩展，无需通用外壳。
func RawSegment(name string) bool {
	switch name {
	case "json", "xml", "music", "share", "location", "rps", "dice", "shake", "contact", "markdown":
		return true
	}
	return false
}

// decodedSegment 在转换之前保留各字段的原始 JSON，包括数字的十进制表示。
type decodedSegment struct {
	Type string                     `json:"type"`
	Data map[string]json.RawMessage `json:"data"`
}

// MessageChain 解析数组上报，将回复绑定到当前会话，并保留未知片段。
func MessageChain(raw json.RawMessage, session string) (msg.Chain, error) {
	// 1. 只接收数组上报，未知片段随后以原始扩展保留。
	chain := msg.Chain{}
	var segments []decodedSegment
	if err := json.Unmarshal(raw, &segments); err != nil {
		return chain, fmt.Errorf("decode onebot message array: %w", err)
	}
	if segments == nil {
		return chain, errors.New("missing onebot message array")
	}

	// 2. 按上报顺序分派片段，遇到转换错误时保留此前产生的内容。
	for _, segment := range segments {
		var err error
		chain, err = appendSegment(chain, segment, session)
		if err != nil {
			return chain, err
		}
	}
	return chain, nil
}

// appendSegment 按类型选择转换规则，并返回已累积的消息链。
func appendSegment(chain msg.Chain, segment decodedSegment, session string) (msg.Chain, error) {
	switch segment.Type {
	case "text":
		return appendScalar(chain, segment, "text", session)
	case "at":
		return appendScalar(chain, segment, "qq", session)
	case "reply", "face":
		return appendScalar(chain, segment, "id", session)
	case "markdown":
		return appendMarkdown(chain, segment)
	case "image", "video", "record", "file":
		return appendMedia(chain, segment, session)
	case "forward":
		var id string
		if err := json.Unmarshal(segment.Data["id"], &id); err != nil || id == "" {
			return chain, errors.New("invalid onebot forward id")
		}
		chain = append(chain, msg.ForwardSegment{PlatformForwardID: id})
		return chain, nil
	default:
		return appendExtension(chain, segment)
	}
}

// appendScalar 读取文本和平台 ID，保留精度并将回复绑定到来源会话。
func appendScalar(chain msg.Chain, segment decodedSegment, field, session string) (msg.Chain, error) {
	// 1. 按原始十进制表示读取平台 ID，文本字段仅接收字符串。
	var scalar json.Number
	var value *string
	if segment.Type != "text" {
		if err := json.Unmarshal(segment.Data[field], &scalar); err == nil {
			v := scalar.String()
			value = &v
		}
	}
	if value == nil {
		if err := json.Unmarshal(segment.Data[field], &value); err != nil {
			return chain, fmt.Errorf("decode onebot %s segment: %w", segment.Type, err)
		}
	}
	if value == nil {
		return chain, fmt.Errorf("missing onebot %s segment value", segment.Type)
	}

	// 2. 按类型生成 SDK 片段，回复引用绑定到来源会话。
	if segment.Type == "text" {
		chain = append(chain, msg.TextSegment{Text: *value})
		return chain, nil
	}
	if segment.Type == "face" {
		chain = append(chain, msg.Extension(AdapterID, "onebot11.face", 1, segmentpkg.Face{ID: *value}))
		return chain, nil
	}
	if segment.Type == "at" && *value == "all" {
		chain = append(chain, msg.Extension(AdapterID, "onebot11.at_all", 1, segmentpkg.Empty{}))
		return chain, nil
	}
	id, err := strconv.ParseInt(*value, 10, 64)
	if err != nil {
		return chain, fmt.Errorf("parse onebot %s segment ID: %w", segment.Type, err)
	}
	platformID := strconv.FormatInt(id, 10)
	if segment.Type == "at" {
		chain = append(chain, msg.Mention(platformID))
	} else {
		chain = append(chain, msg.Quote(msg.Ref(session, platformID)))
	}
	return chain, nil
}

// appendMarkdown 生成可读正文，并保留完整平台载荷作为扩展。
func appendMarkdown(chain msg.Chain, segment decodedSegment) (msg.Chain, error) {
	// 1. 优先采用 markdown 字段，再尝试 content。
	var text string
	for _, key := range []string{"markdown", "content"} {
		if value, ok := segment.Data[key]; ok {
			if json.Unmarshal(value, &text) == nil {
				break
			}
		}
	}
	if text != "" {
		chain = append(chain, msg.Markdown(text))
	}

	// 2. 保留原始扩展，即使没有可提取的正文。
	raw, err := json.Marshal(segment.Data)
	if err != nil {
		return chain, err
	}
	chain = append(chain, msg.Extension(AdapterID, "onebot11.markdown", 1, segmentpkg.Raw{Data: string(raw)}))
	return chain, nil
}

// appendExtension 把平台载荷保留为同名扩展或带类型外壳的通用扩展。
func appendExtension(chain msg.Chain, segment decodedSegment) (msg.Chain, error) {
	raw, err := json.Marshal(segment.Data)
	if err != nil {
		return chain, err
	}
	name := "onebot11." + segment.Type
	if !RawSegment(segment.Type) {
		name = "onebot11.segment"
		raw, err = json.Marshal(segment)
		if err != nil {
			return chain, err
		}
	}
	chain = append(chain, msg.Extension(AdapterID, name, 1, segmentpkg.Raw{Data: string(raw)}))
	return chain, nil
}

// appendMedia 从原始媒体字段生成 SDK 媒体片段。
func appendMedia(chain msg.Chain, segment decodedSegment, session string) (msg.Chain, error) {
	// 1. 读取媒体元数据，并选择 URL、平台文件令牌或原始文件来源。
	var file, url, name string
	for _, field := range []struct {
		key    string
		target *string
	}{{"file", &file}, {"url", &url}, {"name", &name}, {"file_name", &name}} {
		key, target := field.key, field.target
		if value, ok := segment.Data[key]; ok {
			if err := json.Unmarshal(value, target); err != nil {
				return chain, fmt.Errorf("decode media %s: %w", key, err)
			}
		}
	}
	readability := msg.Unreadable
	token := file
	if url != "" {
		token = url
		parsed, err := urlpkg.Parse(url)
		if err != nil {
			return chain, err
		}
		if parsed.Host != "" && (parsed.Scheme == "http" || parsed.Scheme == "https") {
			readability = msg.Readable
		}
	}
	if segment.Type == "file" && url == "" {
		var descriptor PlatformFile
		descriptor.Session = session
		descriptor.Data = segment.Data
		if value, ok := segment.Data["file_id"]; ok {
			if err := json.Unmarshal(value, &descriptor.ID); err != nil {
				return chain, err
			}
		} else {
			descriptor.ID = file
		}
		if descriptor.ID != "" {
			encoded, err := json.Marshal(descriptor)
			if err != nil {
				return chain, err
			}
			token = FileTokenPrefix + base64.RawURLEncoding.EncodeToString(encoded)
			readability = msg.Readable
		}
	}
	if token == "" {
		return chain, fmt.Errorf("missing onebot %s media source", segment.Type)
	}

	// 2. 保留文件大小的整数精度，再创建对应的 SDK 媒体片段。
	source := msg.MediaSource{Incoming: &msg.IncomingMedia{Token: token, Readability: readability}}
	if rawSize, ok := segment.Data["size"]; ok {
		var size json.Number
		if err := json.Unmarshal(rawSize, &size); err != nil {
			return chain, fmt.Errorf("decode media size: %w", err)
		}
		if size != "" {
			value, err := strconv.ParseUint(string(size), 10, 64)
			if err != nil {
				return chain, fmt.Errorf("parse media size: %w", err)
			}
			source.Incoming.Size = value
		}
	}
	switch segment.Type {
	case "image":
		chain = append(chain, msg.Image(source))
	case "video":
		chain = append(chain, msg.Video(source))
	case "record":
		chain = append(chain, msg.Voice(source))
	case "file":
		chain = append(chain, msg.File(source, name))
	}
	return chain, nil
}
