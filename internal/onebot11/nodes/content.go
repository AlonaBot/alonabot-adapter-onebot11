package nodes

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/protocol"
)

// queryContent 仅为查询响应解析 CQ 字符串；实时上报仍要求数组。
func queryContent(raw json.RawMessage) (json.RawMessage, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, errors.New("missing node content")
	}
	if raw[0] != '"' {
		return raw, nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return nil, err
	}
	var segments []protocol.Segment
	unescape := func(value string) string {
		return strings.NewReplacer("&#44;", ",", "&#91;", "[", "&#93;", "]", "&amp;", "&").Replace(value)
	}
	for len(text) > 0 {
		start := strings.Index(text, "[CQ:")
		if start < 0 {
			segments = append(segments, protocol.Segment{Type: "text", Data: map[string]string{"text": unescape(text)}})
			break
		}
		if start > 0 {
			segments = append(segments, protocol.Segment{Type: "text", Data: map[string]string{"text": unescape(text[:start])}})
		}
		end := strings.IndexByte(text[start:], ']')
		if end < 0 {
			data, encodeErr := json.Marshal(segments)
			return data, errors.Join(errors.New("unterminated CQ segment"), encodeErr)
		}
		end += start
		fields := strings.Split(text[start+4:end], ",")
		data := map[string]string{}
		for _, field := range fields[1:] {
			key, value, ok := strings.Cut(field, "=")
			if !ok {
				encoded, encodeErr := json.Marshal(segments)
				return encoded, errors.Join(fmt.Errorf("invalid CQ field %s", strconv.Quote(field)), encodeErr)
			}
			data[key] = unescape(value)
		}
		segments = append(segments, protocol.Segment{Type: fields[0], Data: data})
		text = text[end+1:]
	}
	if segments == nil {
		segments = []protocol.Segment{}
	}
	return json.Marshal(segments)
}

// queryXMLForward 识别查询中的旧式转发卡片，缺少资源 ID 时保留原段并报告展开失败。
func queryXMLForward(raw json.RawMessage) (string, bool, error) {
	var segment struct {
		Data struct {
			Data string `json:"data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &segment); err != nil {
		return "", false, err
	}
	decoder := xml.NewDecoder(strings.NewReader(segment.Data.Data))
	for {
		token, err := decoder.Token()
		if err != nil {
			return "", false, nil
		}
		root, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if root.Name.Local != "msg" {
			return "", false, nil
		}
		attributes := map[string]string{}
		for _, attr := range root.Attr {
			attributes[attr.Name.Local] = attr.Value
		}
		if attributes["serviceID"] != "35" || attributes["action"] != "viewMultiMsg" {
			return "", false, nil
		}
		id := attributes["m_resid"]
		if id == "" {
			return "", true, errcode.Unsupported.New("forward XML card has no resource ID; protocol implementation returned an incomplete node")
		}
		return id, true, nil
	}
}
