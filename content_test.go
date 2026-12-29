package onebot11_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/event"
	"github.com/AlonaBot/alonabot-adapter-onebot11/onebottest"
)

// checkGroupContent 通过真实动作注册和 WebSocket 核对群归属、写入回执和通知。
func checkGroupContent(t *testing.T) {
	server := onebottest.NewServer(t, "")
	core := &groupNoticeCore{events: make(chan *message.Event, 2)}
	call := startGroupSession(t, server, core)

	// 1. 公告发布可省略 data，显式 null 与整型确认也需要原样传到调用方。
	server.Respond("get_msg", func(args map[string]any) (string, int, any) {
		return "ok", 0, map[string]any{"message_id": args["message_id"], "message_type": "group", "group_id": 9}
	})
	for _, tc := range []struct {
		name, endpoint, params, result string
	}{
		{"set_essence_msg", "set_essence_msg", `{"message_id":"-42"}`, `{"result":0}`},
		{"get_essence_msg_list", "get_essence_msg_list", `{}`, `[{"message_id":-42,"sender_id":18,"operator_id":19}]`},
		{"delete_essence_msg", "delete_essence_msg", `{"message_id":"-42"}`, `{"errCode":0}`},
		{"send_group_notice", "_send_group_notice", `{"content":"hello"}`, ""},
		{"get_group_notice", "_get_group_notice", `{}`, `[{"notice_id":"abc","sender_id":19,"publish_time":123,"message":{"text":"hello"}}]`},
		{"delete_group_notice", "_del_group_notice", `{"notice_id":"abc"}`, `null`},
	} {
		server.Respond(tc.endpoint, func(map[string]any) (string, int, any) {
			if tc.result == "" {
				return "ok", 0, onebottest.OmitData{}
			}
			return "ok", 0, json.RawMessage(tc.result)
		})
		before := len(server.Calls())
		raw, failure := call(tc.name, tc.params)
		want := tc.result
		if want == "" {
			want = "null" // Core 的成功响应必须是有效 JSON。
		}
		if failure != nil || string(raw) != want {
			t.Fatalf("%s: %s, %v", tc.name, raw, failure)
		}
		calls := server.Calls()[before:]
		if tc.name == "set_essence_msg" || tc.name == "delete_essence_msg" {
			if len(calls) != 2 || calls[0].Action != "get_msg" || calls[1].Params["message_id"] != json.Number("-42") {
				t.Fatalf("unexpected highlight calls: %+v", calls)
			}
		} else if len(calls) != 1 || calls[0].Params["group_id"] != json.Number("9") {
			t.Fatalf("unexpected group calls: %+v", calls)
		}
		if calls[len(calls)-1].Action != tc.endpoint {
			t.Fatalf("wrong endpoint: %+v", calls)
		}
	}

	// 2. 其他群的消息在执行写操作前就必须被拒绝。
	server.Respond("get_msg", func(map[string]any) (string, int, any) {
		return "ok", 0, map[string]any{"message_id": -42, "message_type": "group", "group_id": 10}
	})
	before := len(server.Calls())
	_, failure := call("delete_essence_msg", `{"message_id":"-42"}`)
	if failure == nil || failure.Code != errcode.FailedPrecondition || len(server.Calls()) != before+1 || server.Calls()[before].Action != "get_msg" {
		t.Fatalf("cross-group operation: %v, %+v", failure, server.Calls()[before:])
	}

	// 3. 两种通知都从通用入口交付，保留清空后的名片及不同的发送者和操作者。
	server.Respond("get_group_info", func(map[string]any) (string, int, any) {
		return "ok", 0, map[string]any{"group_id": 9, "group_name": "test"}
	})
	server.Push(
		json.RawMessage(`{"post_type":"notice","notice_type":"group_card","self_id":1,"time":123,"group_id":9,"user_id":18,"card_old":"old","card_new":""}`),
		json.RawMessage(`{"post_type":"notice","notice_type":"essence","self_id":1,"time":124,"group_id":9,"sub_type":"add","message_id":-42,"sender_id":18,"operator_id":19}`),
	)
	card, err := core.next(t).GroupCard()
	if err != nil || card == nil || card.UserID != "18" || card.CardOld != "old" || card.CardNew != "" {
		t.Fatalf("card: %+v, %v", card, err)
	}
	change, err := core.next(t).Essence()
	if err != nil || change == nil || change.MessageID != "-42" || change.SubType != "add" || change.SenderID != "18" || change.OperatorID != "19" {
		t.Fatalf("highlight: %+v, %v", change, err)
	}
}

// groupNoticeCore 接收测试群的通用通知。
type groupNoticeCore struct {
	adapter.Core
	events chan *message.Event
}

// Emit 在适配器停止时解除等待。
func (c *groupNoticeCore) Emit(ctx context.Context, e *message.Event, _ ...adapter.EmitOption) (bool, error) {
	select {
	case c.events <- e:
		return true, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

// next 按到达顺序读取一条通知，非通用通知或超时会使测试失败。
func (c *groupNoticeCore) next(t *testing.T) event.GenericPayload {
	t.Helper()
	var notice event.GenericPayload
	select {
	case e := <-c.events:
		if e.Type != event.Notice.Name() || json.Unmarshal([]byte(e.Payload.(*message.AdapterEventPayload).PayloadJSON), &notice) != nil {
			t.Fatal("expected a generic OneBot notice")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for a group notice")
	}
	return notice
}
