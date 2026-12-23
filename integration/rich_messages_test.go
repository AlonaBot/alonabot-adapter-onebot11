package onebot11_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/onebottest"
)

// TestRichMessageDelivery 经公开 Adapter 入口验证混排节点及原始扩展的实际平台请求。
func TestRichMessageDelivery(t *testing.T) {
	// 1. 启动真实 Adapter 与模拟平台，分别接收转发和普通消息请求。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server := onebottest.NewServer(t, "")
	server.SetLogin(42, "Alona")
	for _, action := range []string{"send_group_forward_msg", "send_msg"} {
		server.Respond(action, func(map[string]any) (string, int, any) {
			return "ok", 0, map[string]any{"message_id": 101}
		})
	}
	running := startInstance(t, ctx, server, "", newRecordingCore(t))
	target := msg.SID("integration", msg.ChatGroup, "9", "")
	chain := msg.Chain{
		msg.ForwardSegment{Items: []msg.ForwardItem{
			{Chain: msg.Chain{msg.Text("Summary")}},
			{PlatformMessageID: "77"},
		}},
		message.Raw("poke", `{"type":"1","id":9007199254740993}`),
		message.Music("qq", "123"),
		message.CustomMusic("url", "audio", "title", "", ""),
		message.Location(0, 0, "", ""),
	}

	// 2. 预检只计算本地计划，平台调用仍只有启动时的账号查询。
	if status, failure := running.CheckMessage(ctx, target, chain); status != msg.SupportSupported || failure != nil {
		t.Fatalf("preflight = %s, %v", status, failure)
	}
	if calls := server.Calls(); len(calls) != 1 || calls[0].Action != "get_login_info" {
		t.Fatalf("preflight requested platform: %v", calls)
	}

	// 3. 实际发送后核对原始链索引、节点身份和超过 float64 精度范围的整数载荷。
	result, failure := running.SendChain(ctx, target, chain)
	if failure != nil || result.Status != msg.SendAccepted || len(result.PartResults) != 2 {
		t.Fatalf("send = %+v, %v", result, failure)
	}
	for n, part := range result.PartResults {
		if part.Status != msg.PartAccepted || !reflect.DeepEqual(part.SegmentIndexes, [][]uint32{{0}, {1, 2, 3, 4}}[n]) || !reflect.DeepEqual(part.PlatformMessageIDs, []string{"101"}) {
			t.Fatalf("part %d = %+v", n, part)
		}
	}
	calls := server.Calls()[1:]
	wantNodes := []any{
		map[string]any{"type": "node", "data": map[string]any{"user_id": "42", "nickname": "Alona", "content": []any{map[string]any{"type": "text", "data": map[string]any{"text": "Summary"}}}}},
		map[string]any{"type": "node", "data": map[string]any{"id": "77"}},
	}
	wantSegment := []any{map[string]any{"type": "poke", "data": map[string]any{"type": "1", "id": json.Number("9007199254740993")}},
		map[string]any{"type": "music", "data": map[string]any{"type": "qq", "id": "123"}},
		map[string]any{"type": "music", "data": map[string]any{"type": "custom", "url": "url", "audio": "audio", "title": "title"}},
		map[string]any{"type": "location", "data": map[string]any{"lat": json.Number("0"), "lon": json.Number("0")}},
	}
	if len(calls) != 2 || calls[0].Action != "send_group_forward_msg" || calls[1].Action != "send_msg" || !reflect.DeepEqual(calls[0].Params["messages"], wantNodes) || !reflect.DeepEqual(calls[1].Params["message"], wantSegment) {
		t.Fatalf("platform calls = %#v", calls)
	}

	// 4. 原始数据损坏时，SDK 编码消息链应保留 JSON 语法错误。
	var syntaxError *json.SyntaxError
	if _, err := json.Marshal(msg.Chain{message.Raw("poke", `{`)}); !errors.As(err, &syntaxError) {
		t.Fatalf("expected JSON syntax error, got %v", err)
	}
}

// TestPartialMessageDelivery 验证平台拒绝转发后保留首条消息 ID，且不发送第三段。
func TestPartialMessageDelivery(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server := onebottest.NewServer(t, "")
	server.SetLogin(42, "Alona")
	server.Respond("send_msg", func(map[string]any) (string, int, any) {
		return "ok", 0, map[string]any{"message_id": 101}
	})
	server.Respond("send_group_forward_msg", func(map[string]any) (string, int, any) {
		return "failed", 100, map[string]any{}
	})
	running := startInstance(t, ctx, server, "", newRecordingCore(t))
	target := msg.SID("integration", msg.ChatGroup, "9", "")
	result, failure := running.SendChain(ctx, target, msg.Chain{
		msg.Text("First"),
		msg.ForwardSegment{Items: []msg.ForwardItem{{PlatformMessageID: "77"}}},
		msg.Text("Not sent"),
	})
	if failure == nil || failure.Code != errcode.FailedPrecondition || result == nil || result.Status != msg.SendPartial {
		t.Fatalf("expected partial delivery, got result=%+v failure=%v", result, failure)
	}
	if result.PrimaryPlatformMessageID != "101" || !reflect.DeepEqual(result.PlatformMessageIDs, []string{"101"}) {
		t.Fatalf("unexpected message IDs: %+v", result)
	}
	want := []msg.PartStatus{msg.PartAccepted, msg.PartRejected, msg.PartNotAttempted}
	if len(result.PartResults) != len(want) {
		t.Fatalf("unexpected receipts: %+v", result.PartResults)
	}
	for n, part := range result.PartResults {
		if part.Status != want[n] || part.PartIndex != uint32(n) || !reflect.DeepEqual(part.SegmentIndexes, []uint32{uint32(n)}) {
			t.Fatalf("receipt %d = %+v", n, part)
		}
	}
	if !reflect.DeepEqual(result.PartResults[0].PlatformMessageIDs, []string{"101"}) || result.PartResults[2].Error != nil {
		t.Fatalf("unexpected receipt payloads: %+v", result.PartResults)
	}
	calls := server.Calls()
	if len(calls) != 3 || calls[0].Action != "get_login_info" || calls[1].Action != "send_msg" || calls[2].Action != "send_group_forward_msg" {
		t.Fatalf("unexpected platform calls: %+v", calls)
	}
}
