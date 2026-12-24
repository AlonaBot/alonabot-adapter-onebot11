package onebot11_test

import (
	"context"
	"encoding/json"
	"maps"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11"
	"github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/onebottest"
)

// TestGroupMessageHistoryAction 通过群聊动作验证首页、负数消息 ID 续页和动作缺失错误。
func TestGroupMessageHistoryAction(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server := onebottest.NewServer(t, "")

	// 1. 冻结公开动作注册表并连接模拟端。
	bound := adapter.Bind(onebot11.New())
	if _, err := bound.Freeze(); err != nil {
		t.Fatal(err)
	}
	running := startInstance(t, ctx, server, "", newRecordingCore(t))
	group := message.SID("integration", message.ChatGroup, "9", "")

	// 2. 核对每页发出的全部参数和返回的消息 ID。
	const name = "get_group_msg_history"
	for _, test := range []struct {
		params string
		want   map[string]any
		id     int64
	}{
		{`{"count":2}`, map[string]any{"group_id": json.Number("9"), "count": json.Number("2")}, -42},
		{`{"message_id":"-42"}`, map[string]any{"group_id": json.Number("9"), "message_id": json.Number("-42"), "message_seq": json.Number("-42")}, 3},
	} {
		server.Respond(name, func(params map[string]any) (string, int, any) {
			if !maps.Equal(params, test.want) {
				t.Errorf("params = %v, want %v", params, test.want)
			}
			return "ok", 0, map[string]any{"messages": []map[string]any{{"message_id": test.id, "message": []any{}}}}
		})
		raw, failure := bound.Action(running, ctx, group, "onebot11."+name, 1, json.RawMessage(test.params))
		if failure != nil {
			t.Fatal(failure)
		}
		var page action.MessageHistory
		if err := json.Unmarshal(raw, &page); err != nil {
			t.Fatal(err)
		}
		if len(page.Messages) != 1 || page.Messages[0].MessageID != test.id {
			t.Fatalf("unexpected page: %s", raw)
		}
	}

	// 3. 实现端缺少该动作时保留 Unsupported。
	server.Respond(name, func(map[string]any) (string, int, any) { return "failed", 1404, nil })
	if _, failure := bound.Action(running, ctx, group, "onebot11."+name, 1, json.RawMessage(`{}`)); failure == nil || failure.Code != errcode.Unsupported {
		t.Fatalf("failure = %v, want Unsupported", failure)
	}
}
