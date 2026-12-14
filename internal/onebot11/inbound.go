package onebot11

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	urlpkg "net/url"
	"strconv"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/perm"
	segmentpkg "github.com/AlonaBot/alonabot-adapter-onebot11/segment"
)

// enrichmentTimeout 限制每条上报的可选查询总耗时，避免无应答的查询阻塞后续交付。
const enrichmentTimeout = time.Second

var errStringMessage = errors.New("onebot implementation must post messages in array format")

type receivedEvent struct {
	raw    json.RawMessage
	source *receiveConnection
}

// onebotPost 只读取标准化所需字段；原始上报始终保留在 Event.PlatformPayload。
type onebotPost struct {
	Time        *int64          `json:"time"` // Unix 秒；指针区分字段缺失与时间 0。
	SelfID      int64           `json:"self_id"`
	PostType    string          `json:"post_type"`
	MessageType string          `json:"message_type"`
	NoticeType  string          `json:"notice_type"`
	SubType     string          `json:"sub_type"`
	MessageID   *int64          `json:"message_id"` // 可缺省，具体事件在归一化边界检查必填项。
	UserID      *int64          `json:"user_id"`
	GroupID     *int64          `json:"group_id"`
	OperatorID  *int64          `json:"operator_id"`
	Message     json.RawMessage `json:"message"`
	Sender      struct {
		Card     string `json:"card"`
		Nickname string `json:"nickname"`
		Role     string `json:"role"`
	} `json:"sender"`
}

// deliverEvents 在来源连接通过账号复核后按入队顺序交付上报，停止时关闭 deliveryDone。
func (i *instance) deliverEvents() {
	defer close(i.deliveryDone)
	for i.receiveCtx.Err() == nil {
		var received receivedEvent
		select { // 等待上报时允许 Stop 立即取消。
		case <-i.receiveCtx.Done():
			return
		case received = <-i.events:
		}
		select { // 上报可以先于登录应答到达，必须等待其所属连接的账号复核。
		case <-i.receiveCtx.Done():
			return
		case <-received.source.checked:
		}
		if !received.source.valid || i.receiveCtx.Err() != nil {
			continue
		}
		event, err := i.normalize(i.receiveCtx, received.raw)
		if errors.Is(err, errStringMessage) {
			i.fail(errcode.FailedPrecondition, errStringMessage.Error())
			return
		}
		if err != nil {
			slog.Warn("onebot event skipped: malformed payload", "adapter_instance_id", i.id, "error", i.config.safeError(err))
			continue
		}
		if event == nil || i.receiveCtx.Err() != nil {
			continue
		}
		// 等待本条应答后才取下一条；accepted=false 同样继续，OneBot 上报没有重放。
		if _, err := i.core.Deliver(i.receiveCtx, event, nil); err != nil {
			if i.receiveCtx.Err() != nil {
				return
			}
			var public *sdk.Error
			if errors.As(err, &public) && public.Code == errcode.FailedPrecondition {
				i.stopReceive()
				return
			}
			slog.Warn("deliver onebot event failed", "adapter_instance_id", i.id, "error", i.config.safeError(err))
		}
	}
}

// normalize 校验上报身份和类别，按群名、提及、引用顺序补充信息，再构建 Core 事件。
func (i *instance) normalize(ctx context.Context, raw json.RawMessage) (*msg.Event, error) {
	// 1. 身份来自已复核的登录账号，错误账号的上报不进入 Core。
	var post onebotPost
	if err := json.Unmarshal(raw, &post); err != nil {
		return nil, fmt.Errorf("decode onebot event: %w", err)
	}
	if strconv.FormatInt(post.SelfID, 10) != i.account.ID {
		slog.Warn("onebot event skipped: self_id does not match the bound account", "adapter_instance_id", i.id)
		return nil, nil
	}
	if post.PostType == "message" && len(post.Message) != 0 && post.Message[0] == '"' {
		return nil, errStringMessage
	}

	// 2. 标准通知归一化，其余通知与请求走已声明的扩展事件。
	group := post.MessageType == "group"
	switch post.PostType {
	case "message":
		if post.MessageType != "private" && post.MessageType != "group" {
			i.ignore(post)
			return nil, nil
		}
	case "notice", "request":
		group = post.GroupID != nil
	default:
		i.ignore(post)
		return nil, nil
	}
	chatID, chatType := post.UserID, msg.ChatPrivate
	if group {
		chatID, chatType = post.GroupID, msg.ChatGroup
	}
	if post.Time == nil || (chatID == nil && post.PostType == "message") {
		return nil, errors.New("missing onebot event time or chat ID")
	}
	event := &msg.Event{AdapterID: AdapterID, AdapterInstanceID: i.id, AccountID: i.account.ID, OccurredAt: time.Unix(*post.Time, 0), PlatformPayload: raw}

	enrichmentContext, cancelEnrichment := context.WithTimeout(ctx, enrichmentTimeout)
	defer cancelEnrichment()
	event.ChatTitle = i.chatTitle(enrichmentContext, post)
	if chatID != nil {
		event.ChatType = chatType
		event.Session = msg.SID(i.id, chatType, strconv.FormatInt(*chatID, 10), "")
	}

	// 3. 消息与通知分别填充对应的事件字段，Core 保留字段留空。
	switch post.PostType {
	case "message":
		chain, err := parseMessage(post, event.Session)
		if err != nil {
			return nil, err
		}
		i.enrichMentions(enrichmentContext, post, chain)
		toMe := i.toMe(enrichmentContext, post.MessageType == "private", chain)
		return messageEvent(post, event, chain, toMe), nil
	case "notice":
		switch post.NoticeType {
		case "group_recall", "friend_recall", "group_increase", "group_decrease":
			return noticeEvent(post, event)
		}
	}
	return extensionEvent(post, event)
}

// ignore 统计不支持的上报类别，并记录脱敏后的类别。
func (i *instance) ignore(post onebotPost) {
	i.ignored++
	slog.Debug("onebot event ignored: unsupported category", "adapter_instance_id", i.id,
		"post_type", i.config.redact.Replace(post.PostType), "notice_type", i.config.redact.Replace(post.NoticeType), "ignored", i.ignored)
}

// parseMessage 检查消息必需的标识和数组片段，不查询平台。
func parseMessage(post onebotPost, session string) (msg.Chain, error) {
	if post.MessageID == nil || (post.SubType != "anonymous" && post.UserID == nil) {
		return nil, errors.New("missing onebot message_id or user_id")
	}
	return messageChain(post.Message, session)
}

// messageEvent 原地写入消息类型、来源 ID、消息、载荷和非匿名操作者。
// post 须已通过 parseMessage 校验；消息和载荷共享 chain。
func messageEvent(post onebotPost, event *msg.Event, chain msg.Chain, toMe bool) *msg.Event {
	// 权限只写平台事实，隐含关系留给 Core 展开。
	if post.SubType != "anonymous" {
		event.Actor = eventActor(event, *post.UserID)
		name := post.Sender.Card
		if name == "" {
			name = post.Sender.Nickname
		}
		if name != "" {
			event.Actor.DisplayName = name
		}
		if post.MessageType == "group" {
			switch post.Sender.Role {
			case "owner":
				event.Actor.Permissions = []string{perm.GroupOwner}
			case "admin":
				event.Actor.Permissions = []string{perm.GroupAdmin}
			}
		} else if post.SubType == "friend" {
			event.Actor.Permissions = []string{perm.PrivateFriend}
		}
	}

	// 来源消息与新消息 payload 使用同一份 Chain。
	platformID := strconv.FormatInt(*post.MessageID, 10)
	event.Type = "message.created"
	event.SourceEventID = platformID
	event.Message = &msg.PlatformMessage{PlatformMessageID: platformID, Chain: chain}
	event.Payload = &msg.CreatedPayload{PlatformMessageID: platformID, Chain: chain, ToMe: toMe}
	return event
}

// toMe 优先用私聊或直接提及判定消息是否发给本机账号，否则查询引用的发送者。
func (i *instance) toMe(ctx context.Context, private bool, chain msg.Chain) bool {
	// 1. 私聊和显式提及已足够判断，无需查询引用消息。
	if private {
		return true
	}
	for _, segment := range chain {
		if mention, ok := segment.(msg.MentionSegment); ok && mention.ExternalUserID == i.account.ID {
			return true
		}
	}

	// 2. 引用只按 get_msg 的实际发送者判断，单次查询失败仍可检查后续引用。
	for _, segment := range chain {
		reference, ok := segment.(msg.ReferenceSegment)
		if !ok {
			continue
		}
		_, platformID, _ := msg.ParseRef(reference.Ref)
		var message struct {
			Sender struct {
				UserID *int64 `json:"user_id"`
			} `json:"sender"`
		}
		if err := i.call(ctx, "get_msg", map[string]any{"message_id": json.Number(platformID)}, &message); err != nil {
			slog.Debug("onebot get_msg failed", "adapter_instance_id", i.id, "error", i.config.safeError(err))
			continue
		}
		if message.Sender.UserID == nil {
			slog.Debug("onebot get_msg response has no sender user_id", "adapter_instance_id", i.id)
			continue
		}
		if strconv.FormatInt(*message.Sender.UserID, 10) == i.account.ID {
			return true
		}
	}
	return false
}

// noticeEvent 原地写入标准撤回或成员变更事件的类型、载荷及可用操作者。
// 调用方须先筛出这两类通知；缺少撤回消息 ID 或成员用户 ID 时返回错误，不修改 event。
func noticeEvent(post onebotPost, event *msg.Event) (*msg.Event, error) {
	switch post.NoticeType {
	case "group_recall", "friend_recall":
		if post.MessageID == nil {
			return nil, errors.New("missing onebot recall message_id")
		}
		event.Type = "message.deleted"
		event.Payload = &msg.DeletedPayload{PlatformMessageIDs: []string{strconv.FormatInt(*post.MessageID, 10)}}
		if post.OperatorID != nil {
			event.Actor = eventActor(event, *post.OperatorID)
		}
	case "group_increase", "group_decrease":
		if post.UserID == nil {
			return nil, errors.New("missing onebot member user_id")
		}
		payload := &msg.MemberPayload{MemberExternalUserID: strconv.FormatInt(*post.UserID, 10)}
		if post.NoticeType == "group_increase" {
			event.Type = "member.joined"
			event.Payload = payload
		} else {
			event.Type = "member.left"
			event.Payload = payload
		}
		if post.OperatorID != nil && *post.OperatorID != 0 && *post.OperatorID != *post.UserID {
			event.Actor = eventActor(event, *post.OperatorID)
		}
	}
	return event, nil
}

// eventActor 将平台用户标识绑定到当前事件所属的适配器实例。
func eventActor(event *msg.Event, userID int64) *msg.Actor {
	return &msg.Actor{ExternalUserID: strconv.FormatInt(userID, 10), AdapterInstanceID: event.AdapterInstanceID}
}

// messageChain 解析数组上报，将回复绑定到当前会话，并保留未知片段。
func messageChain(raw json.RawMessage, session string) (msg.Chain, error) {
	// 1. 只接收数组上报，未知片段随后以原始扩展保留。
	chain := msg.Chain{}
	var segments []struct {
		Type string                     `json:"type"`
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &segments); err != nil {
		return chain, fmt.Errorf("decode onebot message array: %w", err)
	}
	if segments == nil {
		return chain, errors.New("missing onebot message array")
	}

	// 2. 媒体登记入站来源，转发保留资源 ID，普通标量按平台字段转换。
	for _, segment := range segments {
		var field string
		switch segment.Type {
		case "text":
			field = "text"
		case "at":
			field = "qq"
		case "reply":
			field = "id"
		case "markdown":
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
			raw, err := json.Marshal(segment.Data)
			if err != nil {
				return chain, err
			}
			chain = append(chain, msg.Extension(AdapterID, "onebot11.markdown", 1, segmentpkg.Raw{Data: string(raw)}))
			continue
		case "image", "video", "record", "file":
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
				var descriptor platformFile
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
					token = fileTokenPrefix + base64.RawURLEncoding.EncodeToString(encoded)
					readability = msg.Readable
				}
			}
			if token == "" {
				return chain, fmt.Errorf("missing onebot %s media source", segment.Type)
			}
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
			continue
		case "forward":
			var id string
			if err := json.Unmarshal(segment.Data["id"], &id); err != nil || id == "" {
				return chain, errors.New("invalid onebot forward id")
			}
			chain = append(chain, msg.ForwardSegment{PlatformForwardID: id})
			continue
		case "face":
			field = "id"
		default:
			raw, err := json.Marshal(segment.Data)
			if err != nil {
				return chain, err
			}
			name := "onebot11." + segment.Type
			if !rawSegment(segment.Type) {
				name = "onebot11.segment"
				raw, err = json.Marshal(segment)
				if err != nil {
					return chain, err
				}
			}
			chain = append(chain, msg.Extension(AdapterID, name, 1, segmentpkg.Raw{Data: string(raw)}))
			continue
		}

		// 3. 平台 ID 可为数字或字符串；始终保留十进制精度，再绑定当前会话与实例。
		var scalar json.Number
		var value *string
		if segment.Type == "face" || segment.Type == "at" || segment.Type == "reply" {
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
		if segment.Type == "text" {
			chain = append(chain, msg.TextSegment{Text: *value})
			continue
		}
		if segment.Type == "face" {
			chain = append(chain, msg.Extension(AdapterID, "onebot11.face", 1, segmentpkg.Face{ID: *value}))
			continue
		}
		if segment.Type == "at" && *value == "all" {
			chain = append(chain, msg.Extension(AdapterID, "onebot11.at_all", 1, segmentpkg.Empty{}))
			continue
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
	}
	return chain, nil
}
