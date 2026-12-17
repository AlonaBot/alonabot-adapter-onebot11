package outbound

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// forwardNodes 保留节点来源与时间，所有临时文件归最终父操作统一清理。
func (sender Sender) forwardNodes(ctx context.Context, items []msg.ForwardItem) (nodes []protocol.Segment, cleanups []func() error, err error) {
	for _, item := range items {
		data := map[string]any{}
		if item.PlatformMessageID != "" && len(item.Chain) == 0 {
			data["id"] = item.PlatformMessageID
		} else {
			content, cleanup, e := sender.segments(ctx, item.Chain)
			cleanups = append(cleanups, cleanup...)
			if e != nil {
				return nodes, cleanups, e
			}
			data["content"] = content
			account := sender.Account()
			data["user_id"] = account.ID
			data["nickname"] = account.DisplayName
			if item.Source != nil {
				if item.Source.ExternalUserID != "" {
					data["user_id"] = item.Source.ExternalUserID
				}
				if item.Source.DisplayName != "" {
					data["nickname"] = item.Source.DisplayName
				}
			}
			if !item.OccurredAt.IsZero() {
				data["time"] = item.OccurredAt.Unix()
			}
		}
		nodes = append(nodes, protocol.Segment{Type: "node", Data: data})
	}
	return
}

// decodeRawNode 保留 node data 的未知字段和数字原文，将数组 content 解为 type/data 片段以供递归。
func decodeRawNode(raw json.RawMessage) (map[string]any, error) {
	// 1. 字段值保留为原始 JSON，避免经 any 解码后将大整数转为 float64。
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, fmt.Errorf("decode raw node data: %w", err)
	}
	data := make(map[string]any, len(fields))
	for name, value := range fields {
		data[name] = value
	}

	// 2. 仅展开数组正文；缺省或其他形状的 content 保持原值。
	content := fields["content"]
	if len(content) == 0 || content[0] != '[' {
		return data, nil
	}
	var children []struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(content, &children); err != nil {
		return nil, fmt.Errorf("decode raw node content: %w", err)
	}
	segments := make([]protocol.Segment, len(children))
	for n, child := range children {
		segments[n] = protocol.Segment{Type: child.Type, Data: child.Data}
	}
	data["content"] = segments
	return data, nil
}

// materializeMixed 原地展开 node 正文；纯节点数组保留，混合正文中的连续节点上传后改为资源引用。
// onUpload 记录每次上传结果；accepted 表示平台已接受上传，资源 ID 缺失仍会同时返回错误。
func (sender Sender) materializeMixed(ctx context.Context, to string, segments []protocol.Segment, onUpload func(error, bool)) ([]protocol.Segment, error) {
	// 1. 先递归处理子节点；构造节点和原始扩展节点统一为可修改的字段表。
	hasNode, hasOther := false, false
	for index, segment := range segments {
		if segment.Type != "node" {
			hasOther = true
			continue
		}
		hasNode = true
		data, constructed := segment.Data.(map[string]any)
		if !constructed {
			var err error
			data, err = decodeRawNode(segment.Data.(json.RawMessage))
			if err != nil {
				return segments, err
			}
		}
		if content, ok := data["content"].([]protocol.Segment); ok {
			next, err := sender.materializeMixed(ctx, to, content, onUpload)
			if err != nil {
				return segments, err
			}
			data["content"] = next
		}
		segments[index].Data = data
	}
	if !hasNode || !hasOther {
		return segments, nil
	}

	// 2. 按原顺序上传混合正文里的连续节点组，父消息由 executePart 发送。
	var out []protocol.Segment
	for index := 0; index < len(segments); {
		if segments[index].Type != "node" {
			out = append(out, segments[index])
			index++
			continue
		}
		end := index + 1
		for end < len(segments) && segments[end].Type == "node" {
			end++
		}
		params, err := protocol.TargetParams(sender.InstanceID, to)
		if err != nil {
			return segments, err
		}
		delete(params, "message_type")
		delete(params, "user_id")
		params["messages"] = segments[index:end]
		var result struct {
			ResID     string `json:"res_id"`
			ForwardID string `json:"forward_id"`
		}
		if err = sender.Call(ctx, "upload_forward_msg", params, &result); err != nil {
			onUpload(err, false)
			return segments, err
		}
		id := result.ResID
		if id == "" {
			id = result.ForwardID
		}
		if id == "" {
			err = errors.New("upload_forward_msg response has no resource ID")
			onUpload(err, true)
			return segments, err
		}
		onUpload(nil, true)
		out = append(out, protocol.Segment{Type: "forward", Data: map[string]string{"id": id}})
		index = end
	}
	return out, nil
}

// expandSendChain 在单个计划动作开始时展开资源引用，保留原始消息链；查询失败时停止发送。
func (sender Sender) expandSendChain(ctx context.Context, to string, chain msg.Chain) (msg.Chain, error) {
	out := make(msg.Chain, 0, len(chain))
	for _, segment := range chain {
		if extension, ok := segment.(msg.ExtensionSegment); ok && extension.AdapterID == protocol.AdapterID && extension.Name == "onebot11.forward_ref" && extension.Version == 1 {
			var ref struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal([]byte(extension.PayloadJSON), &ref); err != nil {
				return out, err
			}
			if ref.ID == "" {
				return out, errcode.InvalidArgument.New("missing forward resource ID")
			}
			items, err := sender.ReadNodes(ctx, to, msg.ForwardSegment{PlatformForwardID: ref.ID})
			if err != nil {
				return out, err
			}
			segment = msg.ForwardSegment{Items: items}
			segment = queriedMediaForSend(segment)
		}
		if forward, ok := segment.(msg.ForwardSegment); ok {
			if forward.PlatformForwardID != "" && len(forward.Items) == 0 {
				return out, errcode.Unsupported.New("send forward requires items; use onebot11 ForwardRef for resources")
			}
			forward.Items = slices.Clone(forward.Items)
			for index, item := range forward.Items {
				if len(item.Chain) > 0 {
					content, err := sender.expandSendChain(ctx, to, item.Chain)
					if err != nil {
						return out, err
					}
					item.Chain = content
					item.PlatformMessageID = ""
					forward.Items[index] = item
				}
			}
			forward.PlatformForwardID = ""
			segment = forward
		}
		out = append(out, segment)
	}
	return out, nil
}

// queriedMediaForSend 只在 Adapter 内部复用本次平台查询来源，插件侧媒体仍经 Core 授权。
func queriedMediaForSend(segment msg.Segment) msg.Segment {
	source := func(value msg.MediaSource) msg.MediaSource {
		if value.Incoming != nil {
			return msg.MediaSource{PlatformFile: value.Incoming.Token}
		}
		return value
	}
	switch value := segment.(type) {
	case msg.ImageSegment:
		value.Source = source(value.Source)
		return value
	case msg.VideoSegment:
		value.Source = source(value.Source)
		return value
	case msg.VoiceSegment:
		value.Source = source(value.Source)
		return value
	case msg.FileSegment:
		value.Source = source(value.Source)
		return value
	case msg.ForwardSegment:
		for index, item := range value.Items {
			for n, child := range item.Chain {
				item.Chain[n] = queriedMediaForSend(child)
			}
			value.Items[index] = item
		}
		return value
	}
	return segment
}
