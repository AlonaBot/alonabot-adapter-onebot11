package onebot11

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/history"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
)

const (
	groupHistoryAction = "get_group_msg_history"
	historyGroup       = "group_id"
	historyCount       = "count"
	historySequence    = "message_seq"
	actionNotFound     = 1404
)

var _ adapter.HistoryReader = (*instance)(nil)

// SupportsHistory 仅为群聊声明平台历史读取能力。
func (*instance) SupportsHistory(chatType msg.ChatType) bool { return chatType == msg.ChatGroup }

// historyUnsupported 按 OneBot 的动作不存在返回码及实现端常见的不支持文案，判断历史动作是否不可用。
func historyUnsupported(response apiResponse) bool {
	text := strings.ToLower(response.Message + " " + response.Wording)
	return *response.Retcode == actionNotFound || strings.Contains(text, "unsupported") || strings.Contains(text, "not supported") || strings.Contains(text, "unknown action") || strings.Contains(text, "action not found") || strings.Contains(text, "not implemented") || strings.Contains(text, "不支持") || strings.Contains(text, "接口不存在")
}

// PullHistory 从指定群读取一页消息，单条转换失败时同时返回其余记录和错误。
func (i *instance) PullHistory(ctx context.Context, q history.PullRequest) (*history.Page, error) {
	// 1. 群号始终由实例会话确定，续页只提供向前查找的序号。
	target, err := i.targetParams(q.Session)
	if err != nil {
		return nil, err
	}
	group, ok := target[historyGroup].(json.Number)
	if !ok {
		return nil, errcode.Unsupported.New("onebot history requires a group")
	}
	params := map[string]any{historyGroup: group}
	if q.Limit != 0 {
		params[historyCount] = q.Limit
	}
	var before int64
	if q.Token != "" {
		raw, decodeErr := base64.RawURLEncoding.DecodeString(q.Token)
		before, err = strconv.ParseInt(string(raw), 10, 64)
		if decodeErr != nil || err != nil || before <= 0 {
			return nil, errcode.InvalidArgument.New("invalid onebot history token")
		}
		params[historySequence] = before
	}

	// 2. 先处理动作错误，再逐条转换消息。
	var result groupHistoryResponse
	if err := i.callAPI(ctx, groupHistoryAction, params, &result, true); err != nil {
		return nil, safePublic(err)
	}
	return i.historyPage(q, group, before, result)
}

// groupHistoryResponse 保留各条消息原文，到头标志兼容 has_more 与 is_end 两种实现。
type groupHistoryResponse struct {
	Messages []json.RawMessage `json:"messages"`
	HasMore  *bool             `json:"has_more"`
	IsEnd    bool              `json:"is_end"`
}

// historyPage 把一页平台消息转换为归档记录；有转换失败时同时返回已转换的记录和 Unavailable 错误。
func (i *instance) historyPage(q history.PullRequest, group json.Number, before int64, result groupHistoryResponse) (*history.Page, error) {
	// 1. 分开解码各条消息，避免单条字段类型错误丢掉整页。
	if result.Messages == nil {
		return nil, errcode.Unavailable.New("missing onebot history messages")
	}
	page := &history.Page{Supported: true}
	var failures []error
	var oldest int64
	for index, raw := range result.Messages {
		var post struct {
			onebotPost
			Sequence json.Number `json:"message_seq"`
		}
		if err := json.Unmarshal(raw, &post); err != nil {
			failures = append(failures, fmt.Errorf("decode history message %d: %w", index, err))
			continue
		}
		if (post.GroupID != nil && strconv.FormatInt(*post.GroupID, 10) != group.String()) ||
			(post.MessageType != "" && post.MessageType != "group") ||
			(post.SelfID != 0 && strconv.FormatInt(post.SelfID, 10) != i.account.ID) {
			failures = append(failures, fmt.Errorf("history message %d belongs to another conversation", index))
			continue
		}
		if seq, err := post.Sequence.Int64(); err == nil && seq > 0 && (oldest == 0 || seq < oldest) {
			oldest = seq
		}
		if post.Time == nil || post.MessageID == nil || post.UserID == nil && post.SubType != "anonymous" {
			failures = append(failures, fmt.Errorf("missing time, message_id or user_id in history message %d", index))
			continue
		}
		at := time.Unix(*post.Time, 0)
		if at.Before(q.Since) || !q.Until.IsZero() && !at.Before(q.Until) {
			continue
		}
		chain, err := messageChain(post.Message, q.Session)
		if err != nil {
			failures = append(failures, fmt.Errorf("convert history message %d: %w", index, err))
			continue
		}
		record := history.Record{Session: q.Session, PlatformMessageID: strconv.FormatInt(*post.MessageID, 10), Time: at, Chain: chain}
		if post.SubType != "anonymous" {
			record.SenderID = strconv.FormatInt(*post.UserID, 10)
			record.Outgoing = record.SenderID == i.account.ID
			record.DisplayName = post.Sender.Card
			if record.DisplayName == "" {
				record.DisplayName = post.Sender.Nickname
			}
		}
		page.Records = append(page.Records, record)
		if page.Coverage.Since.IsZero() || at.Before(page.Coverage.Since) {
			page.Coverage.Since = at
		}
		if at.After(page.Coverage.Until) {
			page.Coverage.Until = at
		}
	}

	// 2. 短页和空页均无法证明到头；时间过滤前的最小序号决定下一页。
	end := result.IsEnd || result.HasMore != nil && !*result.HasMore
	if !end && oldest > 0 && (before == 0 || oldest < before) {
		page.NextToken = base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(oldest, 10)))
	} else if !end && (before > 0 && oldest >= before || result.HasMore != nil && *result.HasMore) {
		failures = append(failures, errors.New("onebot history has no advancing sequence"))
	}
	if len(failures) > 0 {
		return page, errcode.Unavailable.New(i.config.safeError(errors.Join(failures...)).Error())
	}
	page.Coverage.Complete = end
	return page, nil
}
