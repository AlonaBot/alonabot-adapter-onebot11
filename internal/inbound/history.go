package inbound

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/history"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// HistoryRecord 检查并转换一条群聊消息；同会话的序号不受时间过滤或转换失败影响。
func HistoryRecord(q history.PullRequest, group json.Number, accountID string, index int, raw json.RawMessage) (int64, *history.Record, error) {
	var post struct {
		Post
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
