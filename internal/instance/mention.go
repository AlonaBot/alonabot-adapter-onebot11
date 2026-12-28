package instance

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/inbound"
)

// enrichMentions 补充可选展示名；查询失败时保留提及和整条消息。
func (i *instance) enrichMentions(ctx context.Context, account adapter.Account, post inbound.Post, chain msg.Chain) {
	names := map[string]string{account.ID: account.DisplayName}
	if post.UserID != nil {
		name := post.Sender.Card
		if name == "" {
			name = post.Sender.Nickname
		}
		if name != "" {
			names[strconv.FormatInt(*post.UserID, 10)] = name
		}
	}
	for index, segment := range chain {
		mention, ok := segment.(msg.MentionSegment)
		if !ok || mention.Display != "" {
			continue
		}
		name, known := names[mention.ExternalUserID]
		if !known {
			var user struct {
				Card     string `json:"card"`
				Nickname string `json:"nickname"`
			}
			params := map[string]any{"user_id": mention.ExternalUserID, "no_cache": false}
			action := "get_stranger_info"
			if post.GroupID != nil {
				action = "get_group_member_info"
				params["group_id"] = *post.GroupID
			}
			if err := i.call(ctx, action, params, &user); err != nil {
				slog.Warn(fmt.Sprintf("OneBot11 %s mention display lookup failed (user_id=%v): %v", i.id, mention.ExternalUserID, i.config.SafeError(err)), "instance_id", i.id, "user_id", mention.ExternalUserID, "error", i.config.SafeError(err))
			} else {
				name = user.Card
				if name == "" {
					name = user.Nickname
				}
				if name == "" {
					slog.Warn(fmt.Sprintf("OneBot11 %s mention display lookup returned no name (user_id=%v)", i.id, mention.ExternalUserID), "instance_id", i.id, "user_id", mention.ExternalUserID)
				}
			}
			names[mention.ExternalUserID] = name
		}
		mention.Display = name
		chain[index] = mention
	}
}

// toMe 优先用私聊或直接提及判定消息是否发给本机账号，否则查询引用的发送者。
func (i *instance) toMe(ctx context.Context, accountID string, private bool, chain msg.Chain) bool {
	// 1. 私聊和显式提及已足够判断，无需查询引用消息。
	if private {
		return true
	}
	for _, segment := range chain {
		if mention, ok := segment.(msg.MentionSegment); ok && mention.ExternalUserID == accountID {
			return true
		}
	}

	// 2. 引用只按 get_msg 的实际发送者判断，单次查询失败仍可检查后续引用。
	for _, segment := range chain {
		reference, ok := segment.(msg.ReferenceSegment)
		if !ok {
			continue
		}
		_, platformID, err := msg.ParseRef(reference.Ref)
		if err != nil {
			slog.Debug("onebot reference skipped: invalid reference", "adapter_instance_id", i.id, "error", i.config.SafeError(err))
			continue
		}
		var message struct {
			Sender struct {
				UserID *int64 `json:"user_id"`
			} `json:"sender"`
		}
		if err := i.call(ctx, "get_msg", map[string]any{"message_id": json.Number(platformID)}, &message); err != nil {
			slog.Debug("onebot get_msg failed", "adapter_instance_id", i.id, "error", i.config.SafeError(err))
			continue
		}
		if message.Sender.UserID == nil {
			slog.Debug("onebot get_msg response has no sender user_id", "adapter_instance_id", i.id)
			continue
		}
		if strconv.FormatInt(*message.Sender.UserID, 10) == accountID {
			return true
		}
	}
	return false
}
