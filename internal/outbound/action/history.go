package action

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// groupHistory 仅在同步成功且整页归属核验通过后签发句柄，失败时保留实现端原文。
func groupHistory(ctx context.Context, sid, endpoint string, args map[string]any, call Call) (json.RawMessage, *errcode.Error) {
	var result client.SynchronousData
	if err := call(ctx, endpoint, args, &result); err != nil {
		return result.Raw, protocol.MapError(err)
	}
	page, err := historyReferences(sid, result.Raw, func(row map[string]json.RawMessage) error {
		return checkGroupRow(row, args["group_id"].(json.Number))
	})
	if err != nil {
		return result.Raw, errcode.Unavailable.New("invalid onebot group history: " + err.Error())
	}
	return page, nil
}

// checkGroupRow 核对历史行显式提供的群号和类型，省略时以 Group 策略的目标为准。
func checkGroupRow(row map[string]json.RawMessage, group json.Number) error {
	if value, ok := row["group_id"]; ok {
		var id json.Number
		if err := json.Unmarshal(value, &id); err != nil {
			return err
		}
		if id != group {
			return fmt.Errorf("belongs to another group")
		}
	}
	if value, ok := row["message_type"]; ok {
		var kind string
		if err := json.Unmarshal(value, &kind); err != nil {
			return err
		}
		if kind != message.ChatNameGroup {
			return fmt.Errorf("not a group message")
		}
	}
	return nil
}

// historyReferences 保留未知字段与数字原文，缺少消息 ID 的行不签发句柄。
func historyReferences(sid string, raw json.RawMessage, check func(map[string]json.RawMessage) error) (json.RawMessage, error) {
	// 1. 单独解码消息列表，清除实现端提供的保留字段。
	var page map[string]json.RawMessage
	if err := json.Unmarshal(raw, &page); err != nil {
		return nil, err
	}
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(page["messages"], &rows); err != nil {
		return nil, err
	}
	if rows == nil {
		return nil, fmt.Errorf("missing message list")
	}
	clearHistoryReferences(page)

	// 2. 核实每行归属，不能用平台自报的句柄或其他会话的消息生成引用。
	refs := make([]string, 0, len(rows))
	for i, row := range rows {
		if row == nil {
			return nil, fmt.Errorf("messages[%d] is null", i)
		}
		clearHistoryReferences(row)
		if err := check(row); err != nil {
			return nil, fmt.Errorf("messages[%d]: %w", i, err)
		}
		value, ok := row["message_id"]
		if !ok || string(value) == "null" {
			delete(row, "message_id")
			continue
		}
		var id json.Number
		if err := json.Unmarshal(value, &id); err != nil {
			return nil, err
		}
		if _, failure := parseMessageID(id.String()); failure != nil {
			return nil, fmt.Errorf("messages[%d]: %w", i, failure)
		}
		// 兼容实现端的字符串编号，公开结果仍按 int64 解码。
		row["message_id"] = json.RawMessage(id.String())
		ref := message.Ref(sid, id.String())
		encoded, err := json.Marshal(ref)
		if err != nil {
			return nil, err
		}
		row["message_ref"] = encoded
		refs = append(refs, ref)
	}

	// 3. 顶层列表按行序汇总，空页也返回数组。
	var err error
	page["messages"], err = json.Marshal(rows)
	if err != nil {
		return nil, err
	}
	page["alonabot_message_refs"], err = json.Marshal(refs)
	if err != nil {
		return nil, err
	}
	return json.Marshal(page)
}

// clearHistoryReferences 同时移除 Go JSON 解码器会匹配的大小写变体。
func clearHistoryReferences(fields map[string]json.RawMessage) {
	for key := range fields {
		if strings.EqualFold(key, "message_ref") || strings.EqualFold(key, "alonabot_message_refs") {
			delete(fields, key)
		}
	}
}
