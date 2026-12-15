package onebot11_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11"
	"github.com/AlonaBot/alonabot-adapter-onebot11/onebottest"
)

// TestAddReactionAction 验证同条消息可添加不同表情，并拒绝越权目标与失败回执。
func TestAddReactionAction(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server := onebottest.NewServer(t, "")
	bound := adapter.Bind(onebot11.New())
	if _, err := bound.Freeze(); err != nil {
		t.Fatal(err)
	}
	running, err := bound.Start(ctx, startRequest(t, server, ""), newRecordingCore(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := running.Stop(context.Background()); err != nil {
			t.Error(err)
		}
	})

	const platformAction = "set_msg_emoji_like"
	group := message.SID("integration", message.ChatGroup, "9", "")
	for _, tc := range []struct {
		name, target, emoji, platformGroup string
		status                             string
		result                             any
		wantCode                           errcode.Code
		wantRequests                       int
	}{
		{"first emoji", group, "76", "9", "ok", true, 0, 2},
		{"different emoji on same message", group, "128077", "9", "ok", true, 0, 2},
		{"other group", group, "76", "12", "ok", true, errcode.FailedPrecondition, 1},
		{"other instance", message.SID("other", message.ChatGroup, "9", ""), "76", "9", "ok", true, errcode.Unsupported, 0},
		{"invalid emoji", group, "👍", "9", "ok", true, errcode.InvalidArgument, 0},
		{"platform refused", group, "76", "9", "ok", false, errcode.FailedPrecondition, 2},
		{"missing confirmation", group, "76", "9", "ok", nil, errcode.Unavailable, 2},
		{"unsupported endpoint", group, "76", "9", "failed", nil, errcode.FailedPrecondition, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server.Respond("get_msg", func(map[string]any) (string, int, any) {
				return "ok", 0, map[string]any{"message_id": -42, "message_type": "group", "group_id": json.Number(tc.platformGroup)}
			})
			server.Respond(platformAction, func(map[string]any) (string, int, any) {
				if tc.status == "failed" {
					return tc.status, 1404, nil
				}
				return tc.status, 0, map[string]any{"result": tc.result}
			})
			params, err := json.Marshal(map[string]string{"message_id": "-42", "emoji_id": tc.emoji})
			if err != nil {
				t.Fatal(err)
			}
			before := len(server.Calls())
			raw, failure := bound.Action(running, ctx, tc.target, "onebot11.add_reaction", 1, params)
			if tc.wantCode == 0 {
				if failure != nil || string(raw) != `{"result":true}` {
					t.Fatalf("result = %s, failure = %v", raw, failure)
				}
			} else if failure == nil || failure.Code != tc.wantCode {
				t.Fatalf("failure = %v, want %s", failure, tc.wantCode)
			}
			calls := server.Calls()[before:]
			if len(calls) != tc.wantRequests {
				t.Fatalf("calls = %+v, want %d", calls, tc.wantRequests)
			}
			id := json.Number("-42")
			if len(calls) >= 1 && (calls[0].Action != "get_msg" || !reflect.DeepEqual(calls[0].Params, map[string]any{"message_id": id})) {
				t.Fatalf("unexpected ownership lookup: %+v", calls[0])
			}
			want := map[string]any{"message_id": id, "emoji_id": tc.emoji, "set": true}
			if len(calls) == 2 && (calls[1].Action != platformAction || !reflect.DeepEqual(calls[1].Params, want)) {
				t.Fatalf("reaction = %+v, want %v", calls[1], want)
			}
		})
	}
}
