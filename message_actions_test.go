package onebot11_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	onebot11 "github.com/AlonaBot/alonabot-adapter-onebot11"
	"github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/event"
	"github.com/AlonaBot/alonabot-adapter-onebot11/onebottest"
)

// TestMessageActions 从公开入口验证表情查询、撤销和带私聊锚点的历史读取。
func TestMessageActions(t *testing.T) {
	// 1. 模拟同一账号在群聊和私聊中的两条消息，私聊消息 ID 为负数。
	server := onebottest.NewServer(t, "")
	server.Respond("get_msg", func(p map[string]any) (string, int, any) {
		if p["message_id"] == json.Number("-7") {
			return "ok", 0, json.RawMessage(`{"message_type":"private","message_id":-7,"sender":{"user_id":8}}`)
		}
		return "ok", 0, json.RawMessage(`{"message_type":"group","message_id":4,"group_id":9}`)
	})
	server.Respond("get_emoji_likes", func(map[string]any) (string, int, any) {
		return "ok", 0, json.RawMessage(`{"emoji_like_list":[{"user_id":"8","nick_name":""}]}`)
	})
	server.Respond("set_msg_emoji_like", func(p map[string]any) (string, int, any) {
		return "ok", 0, map[string]bool{"result": p["set"] == false && p["emoji_id"] == "76"}
	})
	server.Respond("get_version_info", func(map[string]any) (string, int, any) {
		return "ok", 0, json.RawMessage(`{"app_name":"NapCat.Onebot","app_version":"4.18.42","protocol_version":"v11"}`)
	})
	server.Respond("get_friend_msg_history", func(p map[string]any) (string, int, any) {
		if p["user_id"] != json.Number("8") || p["message_id"] != json.Number("-7") || p["message_seq"] != "-7" {
			return "failed", 1400, nil
		}
		// NapCat 的私聊历史没有实时上报路径补写的 target_id。
		return "ok", 0, json.RawMessage(`{"messages":[
			{"message_id":-7,"message_type":"private","self_id":1,"user_id":8,"sender":{"user_id":8}},
			{"message_id":3,"message_type":"private","self_id":1,"user_id":1,"sender":{"user_id":1},"post_type":"message_sent","message_sent_type":"self"}
		]}`)
	})

	// 2. 经过 SDK 的动作绑定和真实 WebSocket，检查平台参数与会话生成的引用。
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	bound := adapter.Bind(onebot11.New())
	if _, err := bound.Freeze(); err != nil {
		t.Fatal(err)
	}
	core := &noticeCore{events: make(chan *message.Event, 1)}
	running, err := bound.Start(ctx, adapter.StartRequest{InstanceID: "test", ConfigJSON: []byte(`{"ws_url":"` + server.URL() + `"}`)}, core)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := running.Stop(ctx); err != nil {
			t.Error(err)
		}
	}()
	group := message.SID("test", message.ChatGroup, "9", "")
	private := message.SID("test", message.ChatPrivate, "8", "")
	params := json.RawMessage(`{"message_id":"4","emoji_id":"76"}`)
	raw, failure := bound.Action(running, ctx, group, "onebot11.get_reaction_users", 1, params)
	var users action.ReactionUsers
	if failure != nil || json.Unmarshal(raw, &users) != nil || len(users.Users) != 1 || users.Users[0].UserID != "8" {
		t.Fatalf("users: %s %v", raw, failure)
	}
	if _, failure := bound.Action(running, ctx, group, "onebot11.remove_reaction", 1, params); failure != nil {
		t.Fatal(failure)
	}
	raw, failure = bound.Action(running, ctx, private, "onebot11.get_friend_msg_history", 1, json.RawMessage(`{"message_id":"-7"}`))
	var page action.MessageHistory
	if failure != nil || json.Unmarshal(raw, &page) != nil || len(page.Messages) != 2 || page.Messages[0].MessageRef != message.Ref(private, "-7") || page.Messages[1].MessageRef != message.Ref(private, "3") {
		t.Fatalf("history: %s %v", raw, failure)
	}

	// 3. 增删通知仍只经通用通知交付。
	server.Push(json.RawMessage(`{"post_type":"notice","notice_type":"group_msg_emoji_like","sub_type":"remove","self_id":1,"time":123,"group_id":9,"user_id":8,"message_id":4,"likes":[{"emoji_id":"76","count":0}]}`))
	select {
	case e := <-core.events:
		var notice event.GenericPayload
		if e.Type != event.Notice.Name() || json.Unmarshal([]byte(e.Payload.(*message.AdapterEventPayload).PayloadJSON), &notice) != nil {
			t.Fatal(e)
		}
		change, err := notice.ReactionChanged()
		if err != nil || change == nil || change.Added || change.MessageID != "4" || change.Likes[0].EmojiID != "76" {
			t.Fatalf("change: %+v %v", change, err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

// noticeCore 保存测试收到的第一条通知。
type noticeCore struct {
	adapter.Core
	events chan *message.Event
}

// Emit 在测试关闭时停止等待消费者。
func (c *noticeCore) Emit(ctx context.Context, e *message.Event, _ ...adapter.EmitOption) (bool, error) {
	select {
	case c.events <- e:
		return true, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}
