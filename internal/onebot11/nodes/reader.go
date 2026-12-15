// Package nodes 查询 OneBot 转发节点及原消息引用。
package nodes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/protocol"
)

// Reader 通过指定实例的 OneBot API 读取转发资源和消息引用。
type Reader struct {
	InstanceID string
	AccountID  string
	Call       func(context.Context, string, any, any) error // 使用给定动作与参数调用平台 API，并解码响应；允许结果与错误并存。
}

// Read 在会话 to 内展开 forward，返回有正文的节点及查询或解析错误。
func (r Reader) Read(ctx context.Context, to string, forward msg.ForwardSegment) ([]msg.ForwardItem, error) {
	if _, err := protocol.TargetParams(r.InstanceID, to); err != nil {
		return nil, err
	}
	items, err := r.readNodes(ctx, to, forward, map[string]bool{}, "nodes")
	if err != nil {
		err = fmt.Errorf("nodes: %w", err)
	}
	return items, err
}

// readNodes 用 ancestors 记录当前路径上的资源和消息 ID，退出分支时移除，允许兄弟重复引用。
// path 使用原始输入从 0 起的下标定位错误；返回节点仅保留有正文的条目。
func (r Reader) readNodes(ctx context.Context, to string, forward msg.ForwardSegment, ancestors map[string]bool, path string) (items []msg.ForwardItem, err error) {
	if forward.PlatformForwardID != "" {
		key := "forward:" + forward.PlatformForwardID
		if ancestors[key] {
			return nil, fmt.Errorf("%s: cyclic forward resource %s", path, forward.PlatformForwardID)
		}
		ancestors[key] = true
		defer delete(ancestors, key)
		var raw json.RawMessage
		callErr := r.Call(ctx, "get_forward_msg", map[string]any{"id": forward.PlatformForwardID}, &raw)
		var response struct {
			Message  []json.RawMessage `json:"message"`  // 标准节点数组；显式空数组仍优先。
			Messages []json.RawMessage `json:"messages"` // SnowLuma 节点数组，仅在 message 为 nil 时读取。
		}
		if len(raw) > 0 {
			err = json.Unmarshal(raw, &response)
		}
		err = errors.Join(callErr, err)
		nodes := response.Message
		if nodes == nil {
			nodes = response.Messages
		}
		if len(nodes) == 0 && err == nil {
			return nil, fmt.Errorf("%s: missing forward nodes", path)
		}
		for index, rawNode := range nodes {
			nodePath := fmt.Sprintf("%s[%d]", path, index)
			item, nodeErr := r.readNode(ctx, to, rawNode, ancestors, nodePath)
			if len(item.Chain) > 0 {
				items = append(items, item)
			}
			if nodeErr != nil {
				err = errors.Join(err, nodeErr)
			}
		}
		return items, err
	}
	for index, item := range forward.Items {
		nodePath := fmt.Sprintf("%s[%d]", path, index)
		if item.PlatformMessageID != "" {
			key := "message:" + item.PlatformMessageID
			if ancestors[key] {
				err = errors.Join(err, fmt.Errorf("%s: cyclic message reference %s", nodePath, item.PlatformMessageID))
				continue
			}
			ancestors[key] = true
			var raw json.RawMessage
			callErr := r.Call(ctx, "get_msg", map[string]any{"message_id": item.PlatformMessageID}, &raw)
			var readErr error
			if len(raw) > 0 {
				readErr = protocol.VerifyMessageTarget(raw, item.PlatformMessageID, to, r.AccountID)
				if readErr == nil {
					item, readErr = r.readNode(ctx, to, raw, ancestors, nodePath)
				}
			} else if callErr == nil {
				readErr = errors.New("get_msg returned no message data")
			}
			delete(ancestors, key)
			if len(item.Chain) > 0 {
				items = append(items, item)
			}
			if joined := errors.Join(callErr, readErr); joined != nil {
				err = errors.Join(err, fmt.Errorf("%s: %w", nodePath, joined))
			}
		} else {
			chain, readErr := r.expandQueryChain(ctx, to, item.Chain, ancestors, nodePath)
			item.Chain = chain
			if len(item.Chain) > 0 {
				items = append(items, item)
			}
			if readErr != nil {
				err = errors.Join(err, readErr)
			}
		}
	}
	return items, err
}

// readNode 解码平台节点，按会话展开正文中的引用，并返回已读内容及其错误。
func (r Reader) readNode(ctx context.Context, to string, raw json.RawMessage, ancestors map[string]bool, path string) (item msg.ForwardItem, err error) {
	// 1. 展开 node 外壳，兼容消息正文与转发节点两种平台响应形状。
	var node struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if err = json.Unmarshal(raw, &node); err != nil {
		return item, fmt.Errorf("%s: %w", path, err)
	}
	if node.Type == "node" {
		raw = node.Data
	}
	var data struct {
		ID        json.Number `json:"id"`
		MessageID json.Number `json:"message_id"`
		UserID    json.Number `json:"user_id"`
		Nickname  string      `json:"nickname"`
		Name      string      `json:"name"`
		Time      int64       `json:"time"` // Unix 秒；0 时 OccurredAt 保持零值。
		Sender    struct {
			UserID   json.Number `json:"user_id"`
			Nickname string      `json:"nickname"`
			Card     string      `json:"card"`
		} `json:"sender"`
		Content json.RawMessage `json:"content"`
		Message json.RawMessage `json:"message"`
	}
	if err = json.Unmarshal(raw, &data); err != nil {
		return item, fmt.Errorf("%s: %w", path, err)
	}

	// 2. 有正文时直接读取；仅有 id 的节点回到 get_msg，并先核实归属。
	content := data.Content
	if len(content) == 0 {
		content = data.Message
	}
	if len(content) == 0 && data.ID != "" {
		items, readErr := r.readNodes(ctx, to, msg.ForwardSegment{Items: []msg.ForwardItem{{PlatformMessageID: string(data.ID)}}}, ancestors, path+".id")
		if len(items) > 0 {
			item = items[0]
		}
		return item, readErr
	}

	// 3. 保留平台实际提供的来源与时间，递归展开时同时交回有效内容和读取错误。
	user := string(data.UserID)
	if user == "" {
		user = string(data.Sender.UserID)
	}
	name := data.Nickname
	if name == "" {
		name = data.Name
	}
	if name == "" {
		name = data.Sender.Card
	}
	if name == "" {
		name = data.Sender.Nickname
	}
	item.Source = &msg.ForwardSource{DisplayName: name, ExternalUserID: user}
	if data.Time != 0 {
		item.OccurredAt = time.Unix(data.Time, 0)
	}
	content, parseErr := queryContent(content)
	if content == nil {
		return item, fmt.Errorf("%s.content: %w", path, parseErr)
	}
	item.Chain, err = r.queryChain(ctx, content, to, ancestors, path+".content")
	err = errors.Join(parseErr, err)
	if err == nil && len(item.Chain) == 0 {
		err = errors.New("node content is empty")
	}
	if err != nil {
		return item, fmt.Errorf("%s.content: %w", path, err)
	}
	return item, err
}

// expandQueryChain 展开转发引用；失败时保留可读子节点，略过无内容的失败引用，并汇总错误。
func (r Reader) expandQueryChain(ctx context.Context, to string, chain msg.Chain, ancestors map[string]bool, path string) (msg.Chain, error) {
	var resolved msg.Chain
	var failures []error
	for index, segment := range chain {
		if forward, ok := segment.(msg.ForwardSegment); ok && len(forward.Items) == 0 {
			items, err := r.readNodes(ctx, to, forward, ancestors, fmt.Sprintf("%s[%d]", path, index))
			forward.Items = items
			segment = forward
			if err != nil {
				failures = append(failures, err)
				if len(items) == 0 {
					continue
				}
			}
		}
		resolved = append(resolved, segment)
	}
	return resolved, errors.Join(failures...)
}

// queryChain 按原始片段下标记录错误；单段失败后继续解析，返回内容可能少于输入。
func (r Reader) queryChain(ctx context.Context, raw json.RawMessage, to string, ancestors map[string]bool, path string) (chain msg.Chain, err error) {
	var segments []json.RawMessage
	if err = json.Unmarshal(raw, &segments); err != nil {
		return chain, err
	}
	for index, rawSegment := range segments {
		var header struct {
			Type string `json:"type"`
		}
		if decodeErr := json.Unmarshal(rawSegment, &header); decodeErr != nil {
			err = errors.Join(err, fmt.Errorf("%s[%d]: %w", path, index, decodeErr))
			continue
		}

		// 1. 将可识别的旧式转发卡片转为资源引用；缺少资源 ID 时保留原段并记录错误。
		if header.Type == "xml" {
			forward, recognized, parseErr := queryXMLForward(rawSegment)
			if recognized {
				if parseErr != nil {
					part, decodeErr := protocol.MessageChain(append(append([]byte{'['}, rawSegment...), ']'), to)
					chain = append(chain, part...)
					err = errors.Join(err, fmt.Errorf("%s[%d]: %w", path, index, errors.Join(parseErr, decodeErr)))
					continue
				}
				mapped, encodeErr := json.Marshal(protocol.Segment{Type: "forward", Data: map[string]string{"id": forward}})
				if encodeErr != nil {
					err = errors.Join(err, fmt.Errorf("%s[%d]: %w", path, index, encodeErr))
					continue
				}
				rawSegment = mapped
				header.Type = "forward"
			}
		}

		// 2. 展开节点或普通片段中的子资源，累计当前片段的有效内容和错误。
		if header.Type == "node" {
			item, readErr := r.readNode(ctx, to, rawSegment, ancestors, fmt.Sprintf("%s[%d]", path, index))
			if len(item.Chain) > 0 {
				chain = append(chain, msg.ForwardSegment{Items: []msg.ForwardItem{item}})
			}
			if readErr != nil {
				err = errors.Join(err, readErr)
			}
		} else {
			part, readErr := protocol.MessageChain(append(append([]byte{'['}, rawSegment...), ']'), to)
			if readErr == nil {
				part, readErr = r.expandQueryChain(ctx, to, part, ancestors, fmt.Sprintf("%s[%d]", path, index))
			}
			chain = append(chain, part...)
			if readErr != nil {
				err = errors.Join(err, fmt.Errorf("%s[%d]: %w", path, index, readErr))
			}
		}
	}
	return chain, err
}
