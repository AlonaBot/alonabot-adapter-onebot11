// Package outbound 规划、执行 OneBot 11 出站操作，并汇总平台回执。
package outbound

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// Sender 执行单个适配器实例的出站操作，不持有连接或可变实例状态。
type Sender struct {
	InstanceID string
	Call       func(context.Context, string, any, any) error // 发起平台动作，保留请求可能已写出的错误。
	Account    func() adapter.Account                        // 读取创建转发节点时使用的账号与当前昵称。

	Core         adapter.Core    // 签发媒体地址或分块读取媒体。
	MediaDir     *MediaDirectory // 配置后经共享目录交付。
	MediaURLBase string
	InlineMedia  *client.InlineMedia                                                                   // 收到的 Base64 媒体，转发时还原为内容。
	ReadNodes    func(context.Context, string, msg.ForwardSegment) ([]msg.ForwardItem, *errcode.Error) // 展开已存在的转发资源。
}

// segments 转换片段并返回本次取得的全部清理函数，失败时也由调用者统一回收媒体。
func (sender Sender) segments(ctx context.Context, chain msg.Chain) (out []protocol.Segment, cleanups []func() error, err error) {
	media := func(source msg.MediaSource) (string, error) {
		file, cleanup, err := sender.mediaFile(ctx, source)
		cleanups = append(cleanups, cleanup)
		return file, err
	}
	for _, s := range chain {
		switch s := s.(type) {
		case msg.TextSegment:
			out = append(out, protocol.Segment{Type: "text", Data: map[string]any{"text": s.Text}})
		case msg.MentionSegment:
			out = append(out, protocol.Segment{Type: "at", Data: map[string]any{"qq": s.ExternalUserID}})
		case msg.ImageSegment:
			file, e := media(s.Source)
			if e != nil {
				return out, cleanups, e
			}
			out = append(out, protocol.Segment{Type: "image", Data: map[string]any{"file": file}})
			if s.Caption != "" {
				out = append(out, protocol.Segment{Type: "text", Data: map[string]any{"text": s.Caption}})
			}
		case msg.VideoSegment:
			file, e := media(s.Source)
			if e != nil {
				return out, cleanups, e
			}
			out = append(out, protocol.Segment{Type: "video", Data: map[string]any{"file": file}})
			if s.Caption != "" {
				out = append(out, protocol.Segment{Type: "text", Data: map[string]any{"text": s.Caption}})
			}
		case msg.VoiceSegment:
			file, e := media(s.Source)
			if e != nil {
				return out, cleanups, e
			}
			out = append(out, protocol.Segment{Type: "record", Data: map[string]any{"file": file}})
			if s.Caption != "" {
				out = append(out, protocol.Segment{Type: "text", Data: map[string]any{"text": s.Caption}})
			}
		case msg.FileSegment:
			file, e := media(s.Source)
			if e != nil {
				return out, cleanups, e
			}
			out = append(out, protocol.Segment{Type: "file", Data: map[string]any{"file": file, "name": s.Filename}})
		case msg.ForwardSegment:
			nodes, cleanup, e := sender.forwardNodes(ctx, s.Items)
			cleanups = append(cleanups, cleanup...)
			if e != nil {
				return out, cleanups, e
			}
			out = append(out, nodes...)
		case msg.ExtensionSegment:
			segment, e := extensionSegment(s)
			if e != nil {
				return out, cleanups, e
			}
			out = append(out, segment)
		}
	}
	return
}

// executePart 的 accepted 保留平台已接收事实，后续清理失败会与该事实一并返回。
// unavailable 表示平台未提供可用消息 ID；onUpload 记录父消息前的子资源上传。
func (sender Sender) executePart(ctx context.Context, to string, part sendPart, onUpload func(error, bool)) (id string, unavailable bool, accepted bool, err error) {
	// 1. 获取本动作的目标参数；所有媒体清理函数在返回前统一执行。
	params, err := protocol.TargetParams(sender.InstanceID, to)
	if err != nil {
		return "", false, false, err
	}
	var cleanups []func() error
	defer func() {
		for _, cleanup := range cleanups {
			err = errors.Join(err, cleanup())
		}
	}()

	// 2. 将逻辑动作装配为平台 API，转发的子资源先于父消息上传。
	action := part.action
	switch action {
	case "upload_file":
		file := part.chain[0].(msg.FileSegment)
		var cleanup func() error
		params["file"], cleanup, err = sender.mediaFile(ctx, file.Source)
		cleanups = append(cleanups, cleanup)
		if err != nil {
			return
		}
		params["name"] = file.Filename
		if params["message_type"] == "group" {
			action = "upload_group_file"
		} else {
			action = "upload_private_file"
		}
		delete(params, "message_type")
		unavailable = true
	case "send_forward_msg":
		nodes, cleanup, e := sender.forwardNodes(ctx, part.chain[0].(msg.ForwardSegment).Items)
		cleanups = append(cleanups, cleanup...)
		if e != nil {
			return "", false, false, e
		}
		nodes, e = sender.materializeMixed(ctx, to, nodes, onUpload)
		if e != nil {
			return "", false, false, e
		}
		params["messages"] = nodes
		if params["message_type"] == "group" {
			action = "send_group_forward_msg"
		} else {
			action = "send_private_forward_msg"
		}
		delete(params, "message_type")
	default:
		segments, cleanup, e := sender.segments(ctx, part.chain)
		cleanups = append(cleanups, cleanup...)
		if e != nil {
			return "", false, false, e
		}
		if part.reply != nil {
			segments = append([]protocol.Segment{*part.reply}, segments...)
		}
		params["message"] = segments
	}

	// 3. 记录平台接收状态与消息 ID，异步响应和文件上传允许缺少 ID。
	var response struct {
		MessageID json.Number `json:"message_id"`
	}
	err = sender.Call(ctx, action, params, &response)
	accepted = err == nil
	id = response.MessageID.String()
	if id == "0" {
		id = ""
	}
	unavailable = unavailable || id == ""
	return
}

// SendPlan 验证和分组整链，在执行每一组时才展开其转发资源与读取媒体。
func (sender Sender) SendPlan(to string, chain msg.Chain) ([]adapter.SendOperation, *errcode.Error) {
	parts, err := plan(sender.InstanceID, to, chain)
	if err != nil {
		return nil, protocol.MapError(err)
	}
	operations := make([]adapter.SendOperation, len(parts))
	for index, part := range parts {
		operations[index] = adapter.SendOperation{
			SegmentIndexes: part.indexes,
			Execute: func(ctx context.Context) (*msg.SendResult, *errcode.Error) {
				return sender.sendPart(ctx, to, part)
			},
		}
	}
	return operations, nil
}

// sendPart 发送一个计划动作，保留父动作前的子资源上传、父动作回执和清理错误。
func (sender Sender) sendPart(ctx context.Context, to string, part sendPart) (*msg.SendResult, *errcode.Error) {
	// 1. 只查询本动作引用的资源，验证查询到的未知内容后再执行平台写操作。
	expanded, err := sender.expandSendChain(ctx, to, part.chain)
	if err != nil {
		return adapter.Rejected(), protocol.MapError(err)
	}
	if err := validateChain(expanded, false); err != nil {
		return adapter.Rejected(), protocol.MapError(err)
	}
	part.chain = expanded
	result := &msg.SendResult{}
	recordCapabilities(result, part)

	// 2. 单独记录上传与父消息，任一清理错误也不覆盖平台已接收事实。
	receipt := adapter.NewReceipt(to)
	var acceptedAt time.Time
	uploadFailed := false
	onUpload := func(uploadError error, accepted bool) {
		upload := msg.PartResult{Status: msg.PartAccepted, MessageIDsUnavailable: true, Error: protocol.MapError(uploadError)}
		if uploadError != nil {
			uploadFailed = true
		}
		if accepted {
			acceptedAt = time.Now()
		} else {
			upload.Status = failedPartStatus(uploadError)
			upload.MessageIDsUnavailable = false
		}
		receipt.Add(upload)
	}
	id, unavailable, accepted, err := sender.executePart(ctx, to, part, onUpload)
	safe := protocol.MapError(err)
	parent := msg.PartResult{Error: safe}
	switch {
	case uploadFailed:
		parent.Status = msg.PartNotAttempted
	case !accepted:
		parent.Status = failedPartStatus(err)
	default:
		parent.Status = msg.PartAccepted
		parent.MessageIDsUnavailable = unavailable
		if id != "" {
			parent.PlatformMessageIDs = []string{id}
		}
		acceptedAt = time.Now()
	}
	receipt.Add(parent)
	out, _ := receipt.Result(acceptedAt, result.CapabilitiesUsed)
	return out, safe
}

// recordCapabilities 按动作和片段顺序记录实际用到的能力，合并重复项。
func recordCapabilities(result *msg.SendResult, part sendPart) {
	used := []string{"message.send"}
	if part.reply != nil {
		used = append(used, "message.reference")
	}
	for _, segment := range part.chain {
		switch segment.(type) {
		case msg.VoiceSegment:
			used = append(used, "message.voice")
		case msg.ForwardSegment:
			used = append(used, "message.forward")
		}
	}
	for _, name := range used {
		if !slices.ContainsFunc(result.CapabilitiesUsed, func(c msg.Capability) bool { return c.Name == name }) {
			result.CapabilitiesUsed = append(result.CapabilitiesUsed, msg.Capability{Name: name, Version: 1, Supported: true})
		}
	}
}

// failedPartStatus 区分明确未被接受和请求可能已写出的错误。
func failedPartStatus(err error) msg.PartStatus {
	if protocol.IsUnknown(err) {
		return msg.PartUnknown
	}
	return msg.PartRejected
}

// Delete 按输入顺序撤回，失败后的条目保持未尝试。
func (sender Sender) Delete(ctx context.Context, to string, ids []string) (*msg.DeleteResult, *errcode.Error) {
	if _, err := protocol.TargetParams(sender.InstanceID, to); err != nil {
		return nil, protocol.MapError(err)
	}
	result := &msg.DeleteResult{Session: to}
	var failure *errcode.Error
	for _, id := range ids {
		item := msg.DeleteItemResult{PlatformMessageID: id, Status: msg.PartNotAttempted}
		if failure == nil {
			var receipt client.SynchronousData
			err := sender.Call(ctx, "delete_msg", map[string]any{"message_id": id}, &receipt)
			if err == nil {
				item.Status = msg.PartAccepted
			} else {
				failure = protocol.MapError(err)
				item.Error = failure
				item.Status = failedPartStatus(err)
			}
		}
		result.Items = append(result.Items, item)
	}
	return result, failure
}
