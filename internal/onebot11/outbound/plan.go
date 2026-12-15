package outbound

import (
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/protocol"
)

// sendPart 保存一个发送动作；引用另存 reply，媒体取件和平台请求留到 executePart。
type sendPart struct {
	action  string // send_msg、send_forward_msg 或 upload_file，由执行阶段选择具体平台 API。
	chain   msg.Chain
	indexes []uint32          // 原始顶层链从 0 起的下标；首动作还含 reply 的下标，与 chain 长度可不同。
	reply   *protocol.Segment // 仅首个普通消息动作可携带，nil 表示无回复引用。
}

// validateChain 递归检查可发送格式；nested 表示转发节点内的正文，其中禁止回复引用。
func validateChain(chain msg.Chain, nested bool) error {
	for _, s := range chain {
		switch s := s.(type) {
		case msg.TextSegment:
			if len(s.Entities) > 0 {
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
			if s.AdapterID != protocol.AdapterID || s.Version != 1 {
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
func plan(instanceID, to string, chain msg.Chain) ([]sendPart, error) {
	// 1. 纯校验目标与整链格式，供预检和发送共用。
	if _, err := protocol.TargetParams(instanceID, to); err != nil {
		return nil, err
	}
	if err := validateChain(chain, false); err != nil {
		return nil, err
	}

	// 2. 按平台动作拆分正文，并保留每个动作对应的原始片段下标。
	var parts []sendPart
	var reply *protocol.Segment
	for index, s := range chain {
		if ref, ok := s.(msg.ReferenceSegment); ok {
			sid, id, err := msg.ParseRef(ref.Ref)
			if err != nil {
				return nil, err
			}
			if sid != to || reply != nil {
				return nil, errcode.Unsupported.New(replyRule + ": reply must reference this instance and target")
			}
			reply = &protocol.Segment{Type: "reply", Data: map[string]any{"id": id}}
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
