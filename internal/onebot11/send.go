package onebot11

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
)

type wireSegment struct {
	Type string `json:"type"`
	Data any    `json:"data"` // 字段表或 json.RawMessage；原始载荷保留扩展字段与数字精度。
}

// sendPart 保存一个发送动作；引用另存 reply，媒体取件和平台请求留到 executePart。
type sendPart struct {
	action  string // send_msg、send_forward_msg 或 upload_file，由执行阶段选择具体平台 API。
	chain   msg.Chain
	indexes []uint32     // 原始顶层链从 0 起的下标；首动作还含 reply 的下标，与 chain 长度可不同。
	reply   *wireSegment // 仅首个普通消息动作可携带，nil 表示无回复引用。
}

// validateChain 递归检查可发送格式；nested 表示转发节点内的正文，其中禁止回复引用。
func validateChain(chain msg.Chain, nested bool) error {
	for _, s := range chain {
		switch s := s.(type) {
		case msg.TextSegment:
			if s.Format == msg.FormatMarkdown || len(s.Entities) > 0 {
				return errcode.Unsupported.New(plainTextRule + ": rich text is unsupported")
			}
		case msg.ImageSegment:
			if s.Alt != "" {
				return errcode.Unsupported.New(mediaRule + ": image alt is unsupported")
			}
			if err := validateInline(s.Source); err != nil {
				return err
			}
		case msg.VideoSegment:
			if err := validateInline(s.Source); err != nil {
				return err
			}
		case msg.VoiceSegment:
			if err := validateInline(s.Source); err != nil {
				return err
			}
		case msg.FileSegment:
			if s.Caption != "" {
				return errcode.Unsupported.New(mediaRule + ": file captions are unsupported")
			}
			if err := validateInline(s.Source); err != nil {
				return err
			}
		case msg.MentionSegment:
		case msg.ReferenceSegment:
			if nested {
				return errcode.Unsupported.New(replyRule + ": nested reply is unsupported")
			}
		case msg.ForwardSegment:
			if s.PlatformForwardID != "" || len(s.Items) == 0 {
				return errcode.Unsupported.New(forwardRule + ": send forward requires nonempty items")
			}
			for _, item := range s.Items {
				if (len(item.Chain) == 0) == (item.PlatformMessageID == "") {
					return errcode.InvalidArgument.New(forwardRule + ": forward item requires content or message ID")
				}
				if err := validateChain(item.Chain, true); err != nil {
					return err
				}
			}
		case msg.ExtensionSegment:
			if s.AdapterID != AdapterID || s.Version != 1 {
				return errcode.Unsupported.New(extensionRule + ": unsupported extension")
			}
			if _, err := extensionSegment(s); err != nil {
				return err
			}
		default:
			return errcode.Unsupported.New(unsupportedRule + ": unsupported onebot segment")
		}
	}
	return nil
}

// plan 校验整链并按平台物理操作分组，保留原始片段下标；此阶段不读取媒体或请求平台。
func (i *instance) plan(to string, chain msg.Chain) ([]sendPart, error) {
	// 1. 纯校验目标与整链格式，供预检和发送共用。
	if _, err := targetParams(to); err != nil {
		return nil, err
	}
	if err := validateChain(chain, false); err != nil {
		return nil, err
	}

	// 2. 按平台动作拆分正文，并保留每个动作对应的原始片段下标。
	var parts []sendPart
	var reply *wireSegment
	for index, s := range chain {
		if ref, ok := s.(msg.ReferenceSegment); ok {
			sid, id, instanceID, err := msg.ParseRef(ref.Ref)
			if err != nil {
				return nil, err
			}
			if sid != to || (instanceID != "" && instanceID != i.id) || reply != nil {
				return nil, errcode.Unsupported.New(replyRule + ": reply must reference this instance and target")
			}
			reply = &wireSegment{"reply", map[string]any{"id": id}}
			continue
		}
		action := "send_msg"
		separate := false
		switch segment := s.(type) {
		case msg.VideoSegment, msg.VoiceSegment:
			separate = true
		case msg.FileSegment:
			action = "upload_file"
			separate = true
		case msg.ExtensionSegment:
			if segment.Name == "onebot11.forward_ref" {
				action = "send_forward_msg"
				separate = true
			}
		case msg.ForwardSegment:
			action = "send_forward_msg"
			separate = true
		}
		if separate || len(parts) == 0 || parts[len(parts)-1].action != "send_msg" {
			parts = append(parts, sendPart{action: action})
		} else if len(parts[len(parts)-1].chain) > 0 {
			switch parts[len(parts)-1].chain[0].(type) {
			case msg.VideoSegment, msg.VoiceSegment:
				parts = append(parts, sendPart{action: action})
			}
		}
		part := &parts[len(parts)-1]
		part.chain = append(part.chain, s)
		part.indexes = append(part.indexes, uint32(index))
	}

	// 3. 回复附加到首个普通消息动作，回执索引同时包含被移出的引用片段。
	if reply != nil {
		if len(parts) == 0 || parts[0].action != "send_msg" {
			return nil, errcode.Unsupported.New(replyRule + ": reply requires a message as first operation")
		}
		parts[0].reply = reply
		for n, s := range chain {
			if _, ok := s.(msg.ReferenceSegment); ok {
				parts[0].indexes = append([]uint32{uint32(n)}, parts[0].indexes...)
			}
		}
	}
	return parts, nil
}

// segments 转换片段并返回本次取得的全部清理函数，失败时也由调用者统一回收媒体。
func (i *instance) segments(ctx context.Context, chain msg.Chain) (out []wireSegment, cleanups []func() error, err error) {
	media := func(source msg.MediaSource) (string, error) {
		file, cleanup, err := i.mediaFile(ctx, source)
		cleanups = append(cleanups, cleanup)
		return file, err
	}
	for _, s := range chain {
		switch s := s.(type) {
		case msg.TextSegment:
			out = append(out, wireSegment{"text", map[string]any{"text": s.Text}})
		case msg.MentionSegment:
			out = append(out, wireSegment{"at", map[string]any{"qq": s.ExternalUserID}})
		case msg.ImageSegment:
			file, e := media(s.Source)
			if e != nil {
				return out, cleanups, e
			}
			out = append(out, wireSegment{"image", map[string]any{"file": file}})
			if s.Caption != "" {
				out = append(out, wireSegment{"text", map[string]any{"text": s.Caption}})
			}
		case msg.VideoSegment:
			file, e := media(s.Source)
			if e != nil {
				return out, cleanups, e
			}
			out = append(out, wireSegment{"video", map[string]any{"file": file}})
			if s.Caption != "" {
				out = append(out, wireSegment{"text", map[string]any{"text": s.Caption}})
			}
		case msg.VoiceSegment:
			file, e := media(s.Source)
			if e != nil {
				return out, cleanups, e
			}
			out = append(out, wireSegment{"record", map[string]any{"file": file}})
			if s.Caption != "" {
				out = append(out, wireSegment{"text", map[string]any{"text": s.Caption}})
			}
		case msg.FileSegment:
			file, e := media(s.Source)
			if e != nil {
				return out, cleanups, e
			}
			out = append(out, wireSegment{"file", map[string]any{"file": file, "name": s.Filename}})
		case msg.ForwardSegment:
			nodes, cleanup, e := i.forwardNodes(ctx, s.Items)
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
func (i *instance) executePart(ctx context.Context, to string, part sendPart, onUpload func(error, bool)) (id string, unavailable bool, accepted bool, err error) {
	// 1. 获取本动作的目标参数；所有媒体清理函数在返回前统一执行。
	params, err := targetParams(to)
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
		params["file"], cleanup, err = i.mediaFile(ctx, file.Source)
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
		nodes, cleanup, e := i.forwardNodes(ctx, part.chain[0].(msg.ForwardSegment).Items)
		cleanups = append(cleanups, cleanup...)
		if e != nil {
			return "", false, false, e
		}
		nodes, e = i.materializeMixed(ctx, to, nodes, onUpload)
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
		segments, cleanup, e := i.segments(ctx, part.chain)
		cleanups = append(cleanups, cleanup...)
		if e != nil {
			return "", false, false, e
		}
		if part.reply != nil {
			segments = append([]wireSegment{*part.reply}, segments...)
		}
		params["message"] = segments
	}

	// 3. 记录平台接收状态与消息 ID，异步响应和文件上传允许缺少 ID。
	var response struct {
		MessageID json.Number `json:"message_id"`
	}
	err = i.callAPI(ctx, action, params, &response, true)
	accepted = err == nil
	id = response.MessageID.String()
	if id == "0" {
		id = ""
	}
	unavailable = unavailable || id == ""
	return
}

// safePublic 保留完整诊断文本，将平台错误码、取消和超时映射为协议错误。
func safePublic(err error) *errcode.Error {
	if err == nil {
		return nil
	}
	var public *sdk.Error
	if errors.As(err, &public) {
		return &errcode.Error{Code: public.Code, Message: err.Error()}
	}
	code := errcode.Internal
	if errors.Is(err, context.Canceled) {
		code = errcode.Cancelled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		code = errcode.DeadlineExceeded
	}
	return &errcode.Error{Code: code, Message: err.Error()}
}

// SendChain 将整链交给平台发送计划，保留原始片段下标与全部物理回执。
func (i *instance) SendChain(ctx context.Context, to string, chain msg.Chain) (*msg.SendResult, *errcode.Error) {
	return i.Send(ctx, to, chain)
}

// SendText 发送纯文本，沿用整链校验与物理回执。
func (i *instance) SendText(ctx context.Context, to string, segment msg.TextSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// SendMention 发送独立提及，沿用整链校验与物理回执。
func (i *instance) SendMention(ctx context.Context, to string, segment msg.MentionSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// SendImage 发送图片及其说明，沿用媒体取件和回收流程。
func (i *instance) SendImage(ctx context.Context, to string, segment msg.ImageSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// SendVideo 发送视频及其说明，保留独立物理操作的回执。
func (i *instance) SendVideo(ctx context.Context, to string, segment msg.VideoSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// SendVoice 发送语音及其说明，保留独立物理操作的回执。
func (i *instance) SendVoice(ctx context.Context, to string, segment msg.VoiceSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// SendFile 上传文件，保留平台已接收但未提供消息 ID 的回执。
func (i *instance) SendFile(ctx context.Context, to string, segment msg.FileSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// SendForward 发送递归转发节点，保留子资源上传与父消息的物理回执。
func (i *instance) SendForward(ctx context.Context, to string, segment msg.ForwardSegment) (*msg.SendResult, *errcode.Error) {
	return i.SendChain(ctx, to, msg.Chain{segment})
}

// Send 先完成整链计划，再逐项发送；首次失败后保留未尝试部分与已确认回执。
func (i *instance) Send(ctx context.Context, to string, chain msg.Chain) (*msg.SendResult, *errcode.Error) {
	// 1. 展开资源引用并完成整链计划，正文发送前即可拒绝本地格式错误。
	chain, err := i.expandSendChain(ctx, to, chain)
	if err != nil {
		return nil, safePublic(err)
	}
	parts, err := i.plan(to, chain)
	if err != nil {
		return nil, safePublic(err)
	}

	// 2. 按动作发送并记录子资源回执；首次错误后的父动作保持未尝试。
	result := &msg.SendResult{Session: to, AdapterInstanceID: i.id, Status: msg.SendAccepted}
	var failure *errcode.Error
	for index, part := range parts {
		receipt := msg.PartResult{PartIndex: uint32(index), SegmentIndexes: part.indexes, Status: msg.PartNotAttempted}
		if failure == nil {
			used := []string{"message.send"}
			if part.reply != nil {
				used = append(used, "message.reference")
			}
			for _, s := range part.chain {
				switch s.(type) {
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
			uploadFailed := false
			onUpload := func(uploadError error, accepted bool) {
				upload := msg.PartResult{PartIndex: uint32(len(result.PartResults)), SegmentIndexes: part.indexes, Status: msg.PartAccepted, MessageIDsUnavailable: true}
				if uploadError != nil {
					uploadFailed = true
					upload.Error = safePublic(uploadError)
					if !accepted {
						upload.Status = msg.PartRejected
						var callError *apiCallError
						if errors.As(uploadError, &callError) && callError.attempted {
							upload.Status = msg.PartUnknown
						}
					}
				}
				result.PartResults = append(result.PartResults, upload)
			}
			id, unavailable, accepted, err := i.executePart(ctx, to, part, onUpload)
			if uploadFailed {
				failure = safePublic(err)
				result.Status = msg.SendRejected
				for _, previous := range result.PartResults {
					if previous.Status == msg.PartAccepted {
						result.Status = msg.SendPartial
						break
					}
					if previous.Status == msg.PartUnknown {
						result.Status = msg.SendUnknown
					}
				}
			} else if accepted {
				if err != nil {
					failure = safePublic(err)
					receipt.Error = failure
					if index < len(parts)-1 {
						result.Status = msg.SendPartial
					}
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
			} else {
				failure = safePublic(err)
				receipt.Error = failure
				receipt.Status = msg.PartRejected
				var callError *apiCallError
				if errors.As(err, &callError) && callError.attempted {
					receipt.Status = msg.PartUnknown
				}
				if len(result.PartResults) > 0 {
					result.Status = msg.SendPartial
				} else if receipt.Status == msg.PartUnknown {
					result.Status = msg.SendUnknown
				} else {
					result.Status = msg.SendRejected
				}
			}
		}
		receipt.PartIndex = uint32(len(result.PartResults))
		result.PartResults = append(result.PartResults, receipt)
	}
	if len(result.PlatformMessageIDs) > 0 {
		result.PrimaryPlatformMessageID = result.PlatformMessageIDs[0]
	}
	return result, failure
}

// Delete 按输入顺序撤回，失败后的条目保持未尝试。
func (i *instance) Delete(ctx context.Context, to string, ids []string) (*msg.DeleteResult, *errcode.Error) {
	if _, err := targetParams(to); err != nil {
		return nil, safePublic(err)
	}
	result := &msg.DeleteResult{Session: to, AdapterInstanceID: i.id}
	var failure *errcode.Error
	for _, id := range ids {
		item := msg.DeleteItemResult{PlatformMessageID: id, Status: msg.PartNotAttempted}
		if failure == nil {
			err := i.callAPI(ctx, "delete_msg", map[string]any{"message_id": id}, nil, true)
			if err == nil {
				item.Status = msg.PartAccepted
			} else {
				failure = safePublic(err)
				item.Error = failure
				item.Status = msg.PartRejected
				var callError *apiCallError
				if errors.As(err, &callError) && callError.attempted {
					item.Status = msg.PartUnknown
				}
			}
		}
		result.Items = append(result.Items, item)
	}
	return result, failure
}
