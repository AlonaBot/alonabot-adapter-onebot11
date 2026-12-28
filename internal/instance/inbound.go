package instance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/inbound"
	"github.com/AlonaBot/alonabot-adapter-onebot11/perm"
)

// enrichmentTimeout 限制每条上报的可选查询总耗时，避免无应答的查询阻塞后续交付。
const enrichmentTimeout = time.Second

// errStringMessage 表示平台使用了不支持的字符串上报格式。
var errStringMessage = errors.New("onebot implementation must post messages in array format")

// receivedEvent 保留待交付的上报和负责身份复核的来源连接。
type receivedEvent struct {
	raw    json.RawMessage
	source *receiveConnection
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
			slog.Warn(fmt.Sprintf("OneBot11 %s event skipped: malformed payload: %v", i.id, i.config.SafeError(err)), "instance_id", i.id, "error", i.config.SafeError(err))
			continue
		}
		if event == nil || i.receiveCtx.Err() != nil {
			continue
		}
		// 等待本条应答后才取下一条；accepted=false 同样继续，OneBot 上报没有重放。
		if _, err := i.core.Emit(i.receiveCtx, event); err != nil {
			if i.receiveCtx.Err() != nil {
				return
			}
			var public *errcode.Error
			if errors.As(err, &public) && public.Code == errcode.FailedPrecondition {
				i.stopReceive()
				return
			}
			slog.Warn(fmt.Sprintf("OneBot11 %s could not deliver an event: %v", i.id, i.config.SafeError(err)), "instance_id", i.id, "error", i.config.SafeError(err))
		}
	}
}

// actorPermissions 只授予平台确认的角色，隐含权限由 Core 展开。
func actorPermissions(messageType, subType, role string) []string {
	if messageType == "group" {
		switch role {
		case "owner":
			return []string{perm.GroupOwner}
		case "admin":
			return []string{perm.GroupAdmin}
		}
	} else if subType == "friend" {
		return []string{perm.PrivateFriend}
	}
	return nil
}

// normalize 校验账号和类别，按群名、提及、引用的顺序补全事件。
func (i *instance) normalize(ctx context.Context, raw json.RawMessage) (*msg.Event, error) {
	// 1. 身份来自已复核的登录账号，错误账号的上报不进入 Core。
	var post inbound.Post
	if err := json.Unmarshal(raw, &post); err != nil {
		return nil, fmt.Errorf("decode onebot event: %w", err)
	}
	account := i.Account()
	if strconv.FormatInt(post.SelfID, 10) != account.ID {
		slog.Warn(fmt.Sprintf("OneBot11 %s event skipped: self_id does not match the bound account", i.id), "instance_id", i.id)
		return nil, nil
	}
	if post.PostType == "message" && len(post.Message) != 0 && post.Message[0] == '"' {
		return nil, errStringMessage
	}

	// 2. 筛选上报类别，再按同一查询时限补充群名和消息信息。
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
	event, err := post.BaseEvent(raw, i.id, account.ID, group)
	if err != nil {
		return nil, err
	}

	enrichmentContext, cancelEnrichment := context.WithTimeout(ctx, enrichmentTimeout)
	defer cancelEnrichment()
	event.ChatTitle = post.Sender.Nickname
	if post.GroupID != nil {
		event.ChatTitle = i.groupTitle(enrichmentContext, *post.GroupID)
	}

	// 3. 消息与通知分别填充对应的事件字段，Core 保留字段留空。
	if post.PostType == "message" {
		chain, err := post.ParseMessage(event.Session)
		if err != nil {
			return nil, err
		}
		i.enrichMentions(enrichmentContext, account, post, chain)
		toMe := i.toMe(enrichmentContext, account.ID, post.MessageType == "private", chain)
		return post.MessageEvent(event, chain, toMe, actorPermissions(post.MessageType, post.SubType, post.Sender.Role)), nil
	}
	return post.NonMessageEvent(event)
}

// ignore 统计不支持的上报类别，并记录脱敏后的类别。
func (i *instance) ignore(post inbound.Post) {
	i.ignored++
	slog.Debug("onebot event ignored: unsupported category", "adapter_instance_id", i.id,
		"post_type", i.config.Redact.Replace(post.PostType), "notice_type", i.config.Redact.Replace(post.NoticeType), "ignored", i.ignored)
}
