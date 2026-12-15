package outbound

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/protocol"
)

// extensionSegment 在出站边界解析声明的载荷；原始 JSON 保留数字精度与扩展字段。
// 调用者负责校验 AdapterID 和 Version。
func extensionSegment(extension msg.ExtensionSegment) (protocol.Segment, error) {
	// 1. 处理有专用载荷结构的扩展，其余已声明扩展共用 Raw.Data。
	name, ok := strings.CutPrefix(extension.Name, "onebot11.")
	if !ok {
		return protocol.Segment{}, errcode.Unsupported.New(extensionRule + ": unsupported onebot segment " + extension.Name)
	}
	switch name {
	case "at_all":
		if !json.Valid([]byte(extension.PayloadJSON)) {
			return protocol.Segment{}, errcode.InvalidArgument.New(extensionRule + ": invalid extension JSON")
		}
		return protocol.Segment{Type: "at", Data: map[string]any{"qq": "all"}}, nil
	case "face":
		if !json.Valid([]byte(extension.PayloadJSON)) {
			return protocol.Segment{}, errcode.InvalidArgument.New(extensionRule + ": invalid extension JSON")
		}
		return protocol.Segment{Type: "face", Data: json.RawMessage(extension.PayloadJSON)}, nil
	case "forward_ref":
		var ref struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(extension.PayloadJSON), &ref); err != nil {
			return protocol.Segment{}, fmt.Errorf("%s: decode forward reference: %w", extensionRule, err)
		}
		if ref.ID == "" {
			return protocol.Segment{}, errcode.InvalidArgument.New(extensionRule + ": missing forward resource ID")
		}
		return protocol.Segment{Type: "forward", Data: map[string]any{"id": ref.ID}}, nil
	case "segment":
	default:
		if !protocol.RawSegment(name) {
			return protocol.Segment{}, errcode.Unsupported.New(extensionRule + ": unsupported onebot segment " + extension.Name)
		}
	}
	var raw struct {
		Data string `json:"data"` // JSON 文本；segment 扩展包含 {type,data} 外壳，其余扩展只含平台 data。
	}
	if err := json.Unmarshal([]byte(extension.PayloadJSON), &raw); err != nil {
		return protocol.Segment{}, fmt.Errorf("%s: decode extension: %w", extensionRule, err)
	}
	if !json.Valid([]byte(raw.Data)) {
		return protocol.Segment{}, errcode.InvalidArgument.New(extensionRule + ": invalid raw segment data JSON")
	}

	// 2. 原始 segment 提取 type/data；普通扩展直接以名称作为平台片段类型。
	if name == "segment" {
		var envelope struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal([]byte(raw.Data), &envelope); err != nil {
			return protocol.Segment{}, fmt.Errorf("%s: decode segment envelope: %w", extensionRule, err)
		}
		if envelope.Type == "" || len(envelope.Data) == 0 || envelope.Data[0] != '{' {
			return protocol.Segment{}, errcode.InvalidArgument.New(extensionRule + ": segment requires type and object data")
		}
		return protocol.Segment{Type: envelope.Type, Data: envelope.Data}, nil
	}
	return protocol.Segment{Type: name, Data: json.RawMessage(raw.Data)}, nil
}
