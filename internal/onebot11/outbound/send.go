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
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/protocol"
)

// Sender 执行单个适配器实例的出站操作，不持有连接或可变实例状态。
type Sender struct {
	InstanceID string
	Call       func(context.Context, string, any, any) error                                         // 发起平台动作，保留请求可能已写出的错误。
	Account    func() adapter.Account                                                                // 读取创建转发节点时使用的账号与当前昵称。
	MediaFile  func(context.Context, msg.MediaSource) (string, func() error, error)                  // 解析媒体并返回清理函数。
	ReadNodes  func(context.Context, string, msg.ForwardSegment) ([]msg.ForwardItem, *errcode.Error) // 展开已存在的转发资源。
}

// segments 转换片段并返回本次取得的全部清理函数，失败时也由调用者统一回收媒体。
func (sender Sender) segments(ctx context.Context, chain msg.Chain) (out []protocol.Segment, cleanups []func() error, err error) {
	media := func(source msg.MediaSource) (string, error) {
		file, cleanup, err := sender.MediaFile(ctx, source)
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
		params["file"], cleanup, err = sender.MediaFile(ctx, file.Source)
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

// Send 先完成整链计划，再逐项发送；首次失败后保留未尝试部分与已确认回执。
func (sender Sender) Send(ctx context.Context, to string, chain msg.Chain) (*msg.SendResult, *errcode.Error) {
	// 1. 展开资源引用并完成整链计划，正文发送前即可拒绝本地格式错误。
	chain, err := sender.expandSendChain(ctx, to, chain)
	if err != nil {
		return nil, protocol.PublicError(err)
	}
	parts, err := plan(sender.InstanceID, to, chain)
	if err != nil {
		return nil, protocol.PublicError(err)
	}

	// 2. 按动作发送并记录子资源回执；首次错误后的父动作保持未尝试。
	result := &msg.SendResult{Session: to, Status: msg.SendAccepted}
	var failure *errcode.Error
	for index, part := range parts {
		receipt := msg.PartResult{PartIndex: uint32(index), SegmentIndexes: part.indexes, Status: msg.PartNotAttempted}
		if failure == nil {
			failure = sender.sendPart(ctx, to, part, result, &receipt, index < len(parts)-1)
		}
		receipt.PartIndex = uint32(len(result.PartResults))
		result.PartResults = append(result.PartResults, receipt)
	}
	if len(result.PlatformMessageIDs) > 0 {
		result.PrimaryPlatformMessageID = result.PlatformMessageIDs[0]
	}
	return result, failure
}

// sendPart 执行一个计划动作，将子资源回执插入父回执前；若子资源失败则保留父动作未尝试状态。
func (sender Sender) sendPart(ctx context.Context, to string, part sendPart, result *msg.SendResult, receipt *msg.PartResult, hasNext bool) *errcode.Error {
	recordCapabilities(result, part)
	uploadFailed := false
	onUpload := func(uploadError error, accepted bool) {
		upload := msg.PartResult{PartIndex: uint32(len(result.PartResults)), SegmentIndexes: part.indexes, Status: msg.PartAccepted, MessageIDsUnavailable: true}
		if uploadError != nil {
			uploadFailed = true
			upload.Error = protocol.PublicError(uploadError)
			if !accepted {
				upload.Status = failedPartStatus(uploadError)
			}
		}
		result.PartResults = append(result.PartResults, upload)
	}

	id, unavailable, accepted, err := sender.executePart(ctx, to, part, onUpload)
	failure := protocol.PublicError(err)
	if uploadFailed {
		result.Status = uploadFailureStatus(result.PartResults)
		return failure
	}

	receipt.Error = failure
	if !accepted {
		receipt.Status = failedPartStatus(err)
		switch {
		case len(result.PartResults) > 0:
			result.Status = msg.SendPartial
		case receipt.Status == msg.PartUnknown:
			result.Status = msg.SendUnknown
		default:
			result.Status = msg.SendRejected
		}
		return failure
	}

	receipt.Status = msg.PartAccepted
	receipt.MessageIDsUnavailable = unavailable
	if id != "" {
		receipt.PlatformMessageIDs = []string{id}
		if !slices.Contains(result.PlatformMessageIDs, id) {
			result.PlatformMessageIDs = append(result.PlatformMessageIDs, id)
		}
	}
	result.ProviderAcceptedAt = time.Now()
	if failure != nil && hasNext {
		result.Status = msg.SendPartial
	}
	return failure
}

// uploadFailureStatus 汇总父动作前的回执，任何已接收动作优先于未知状态。
func uploadFailureStatus(receipts []msg.PartResult) msg.SendStatus {
	status := msg.SendRejected
	for _, receipt := range receipts {
		switch receipt.Status {
		case msg.PartAccepted:
			return msg.SendPartial
		case msg.PartUnknown:
			status = msg.SendUnknown
		}
	}
	return status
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
		return nil, protocol.PublicError(err)
	}
	result := &msg.DeleteResult{Session: to}
	var failure *errcode.Error
	for _, id := range ids {
		item := msg.DeleteItemResult{PlatformMessageID: id, Status: msg.PartNotAttempted}
		if failure == nil {
			err := sender.Call(ctx, "delete_msg", map[string]any{"message_id": id}, nil)
			if err == nil {
				item.Status = msg.PartAccepted
			} else {
				failure = protocol.PublicError(err)
				item.Error = failure
				item.Status = failedPartStatus(err)
			}
		}
		result.Items = append(result.Items, item)
	}
	return result, failure
}
