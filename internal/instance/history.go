package instance

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/history"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/inbound"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

const (
	historyGroup    = "group_id"
	historyCount    = "count"
	historySequence = "message_seq"
)

var _ adapter.HistoryReader = (*instance)(nil)

// SupportsHistory 仅为群聊声明历史读取能力，不探测实现端是否提供动作。
func (*instance) SupportsHistory(chatType msg.ChatType) bool { return chatType == msg.ChatGroup }

// PullHistory 通过已复核的连接读取一页群聊历史；转换失败时仍返回有效记录。
func (i *instance) PullHistory(ctx context.Context, q history.PullRequest) (*history.Page, error) {
	// 1. 群号始终由实例会话确定，续页只提供向前查找的序号。
	target, err := protocol.TargetParams(i.id, q.Session)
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
	if err := i.call(ctx, protocol.GroupHistoryAction, params, &result); err != nil {
		return nil, protocol.MapError(err)
	}
	return i.historyPage(q, group, before, result)
}

// groupHistoryResponse 保留各条消息原文，到头标志兼容 has_more 与 is_end 两种实现。
type groupHistoryResponse struct {
	Messages []json.RawMessage `json:"messages"` // 逐条解码，坏记录不会丢掉整页。
	HasMore  *bool             `json:"has_more"` // nil 表示实现端没有提供该标志。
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
		seq, record, err := inbound.HistoryRecord(q, group, i.account.ID, index, i.storeInlineMedia(raw))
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
		return page, errcode.Unavailable.New(i.config.SafeError(errors.Join(failures...)).Error())
	}
	page.Coverage.Complete = end
	return page, nil
}
