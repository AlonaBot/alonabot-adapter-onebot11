package inbound

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/history"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/protocol"
)

const (
	historyGroup    = "group_id"
	historyCount    = "count"
	historySequence = "message_seq"
)

// PullHistory 通过 call 读取当前实例一页群聊历史，单条转换失败时同时返回其余记录和脱敏后的错误。
func PullHistory(ctx context.Context, q history.PullRequest, instanceID, accountID string, call func(context.Context, string, any, any) error, safeError func(error) error) (*history.Page, error) {
	// 1. 群号始终由实例会话确定，续页只提供向前查找的序号。
	target, err := protocol.TargetParams(instanceID, q.Session)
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
	if err := call(ctx, protocol.GroupHistoryAction, params, &result); err != nil {
		return nil, protocol.MapError(err)
	}
	return historyPage(q, group, before, result, accountID, safeError)
}

// groupHistoryResponse 保留各条消息原文，到头标志兼容 has_more 与 is_end 两种实现。
type groupHistoryResponse struct {
	Messages []json.RawMessage `json:"messages"` // 逐条解码，坏记录不会丢掉整页。
	HasMore  *bool             `json:"has_more"` // nil 表示实现端没有提供该标志。
	IsEnd    bool              `json:"is_end"`
}

// historyPage 把一页平台消息转换为归档记录；有转换失败时同时返回已转换的记录和 Unavailable 错误。
func historyPage(q history.PullRequest, group json.Number, before int64, result groupHistoryResponse, accountID string, safeError func(error) error) (*history.Page, error) {
	// 1. 分开解码各条消息，避免单条字段类型错误丢掉整页。
	if result.Messages == nil {
		return nil, errcode.Unavailable.New("missing onebot history messages")
	}
	page := &history.Page{Supported: true}
	var failures []error
	var oldest int64
	for index, raw := range result.Messages {
		seq, record, err := historyRecord(q, group, accountID, index, raw)
		if seq > 0 && (oldest == 0 || seq < oldest) {
			oldest = seq
		}
		if err != nil {
			failures = append(failures, err)
		}
		if record == nil {
			continue
		}

		page.Records = append(page.Records, *record)
		if page.Coverage.Since.IsZero() || record.Time.Before(page.Coverage.Since) {
			page.Coverage.Since = record.Time
		}
		if record.Time.After(page.Coverage.Until) {
			page.Coverage.Until = record.Time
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
		return page, errcode.Unavailable.New(safeError(errors.Join(failures...)).Error())
	}
	page.Coverage.Complete = end
	return page, nil
}

// historyRecord 检查并转换一条群聊消息；同会话的序号不受时间过滤或转换失败影响。
func historyRecord(q history.PullRequest, group json.Number, accountID string, index int, raw json.RawMessage) (int64, *history.Record, error) {
	var post struct {
		onebotPost
		Sequence json.Number `json:"message_seq"`
	}
	if err := json.Unmarshal(raw, &post); err != nil {
		return 0, nil, fmt.Errorf("decode history message %d: %w", index, err)
	}
	if (post.GroupID != nil && strconv.FormatInt(*post.GroupID, 10) != group.String()) ||
		(post.MessageType != "" && post.MessageType != "group") ||
		(post.SelfID != 0 && strconv.FormatInt(post.SelfID, 10) != accountID) {
		return 0, nil, fmt.Errorf("history message %d belongs to another conversation", index)
	}

	seq, err := post.Sequence.Int64()
	if err != nil {
		seq = 0
	}
	if post.Time == nil || post.MessageID == nil || post.UserID == nil && post.SubType != "anonymous" {
		return seq, nil, fmt.Errorf("missing time, message_id or user_id in history message %d", index)
	}
	at := time.Unix(*post.Time, 0)
	if at.Before(q.Since) || !q.Until.IsZero() && !at.Before(q.Until) {
		return seq, nil, nil
	}
	chain, err := protocol.MessageChain(post.Message, q.Session)
	if err != nil {
		return seq, nil, fmt.Errorf("convert history message %d: %w", index, err)
	}

	record := &history.Record{Session: q.Session, PlatformMessageID: strconv.FormatInt(*post.MessageID, 10), Time: at, Chain: chain}
	if post.SubType != "anonymous" {
		record.SenderID = strconv.FormatInt(*post.UserID, 10)
		record.Outgoing = record.SenderID == accountID
		record.DisplayName = post.Sender.Card
		if record.DisplayName == "" {
			record.DisplayName = post.Sender.Nickname
		}
	}
	return seq, record, nil
}
