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

// TestAddSnowLumaReaction 按 SnowLuma 的原始回执模拟群聊回应、身份核对和失败场景。
func TestAddSnowLumaReaction(t *testing.T) {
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

	const (
		lookup  = "get_msg"
		react   = "set_msg_emoji_like"
		version = "get_version_info"
	)
	messageID := json.Number("-42")
	group := message.SID("integration", message.ChatGroup, "9", "")
	private := message.SID("integration", message.ChatPrivate, "7", "")
	groupMessage := map[string]any{"message_id": messageID, "message_type": "group", "group_id": json.Number("9")}
	privateMessage := map[string]any{"message_id": messageID, "message_type": "private", "sender": map[string]int{"user_id": 7}}
	for _, tc := range []struct {
		name, target, emoji                      string
		location, data                           any
		lookupStatus, reactionStatus, app, probe string
		retcode                                  int
		wantCode                                 errcode.Code
		wantActions                              []string
	}{
		{"first group emoji", group, "76", groupMessage, nil, "ok", "ok", "SnowLuma", "ok", 0, 0, []string{lookup, react, version}},
		{"different emoji on same group message", group, "128077", groupMessage, nil, "ok", "ok", "SnowLuma", "ok", 0, 0, []string{lookup, react, version}},
		{"another conversation", group, "76", privateMessage, nil, "ok", "ok", "SnowLuma", "ok", 0, errcode.FailedPrecondition, []string{lookup}},
		{"async ownership", group, "76", groupMessage, nil, "async", "ok", "SnowLuma", "ok", 0, errcode.Unavailable, []string{lookup}},
		{"async null", group, "76", groupMessage, nil, "ok", "async", "SnowLuma", "ok", 0, errcode.Unavailable, []string{lookup, react}},
		{"nonzero retcode", group, "76", groupMessage, nil, "ok", "ok", "SnowLuma", "ok", 1400, errcode.FailedPrecondition, []string{lookup, react}},
		{"malformed reaction data", group, "76", groupMessage, []int{1}, "ok", "ok", "SnowLuma", "ok", 0, errcode.Unavailable, []string{lookup, react}},
		{"another backend", group, "76", groupMessage, nil, "ok", "ok", "Other", "ok", 0, errcode.Unavailable, []string{lookup, react, version}},
		{"async version probe", group, "76", groupMessage, nil, "ok", "ok", "SnowLuma", "async", 0, errcode.Unavailable, []string{lookup, react, version}},
		{"platform rejects private reaction", private, "76", privateMessage, nil, "ok", "failed", "SnowLuma", "ok", 1200, errcode.FailedPrecondition, []string{lookup, react}},
		{"private null is not a SnowLuma success", private, "76", privateMessage, nil, "ok", "ok", "SnowLuma", "ok", 0, errcode.Unsupported, []string{lookup, react, version}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server.Respond(lookup, func(map[string]any) (string, int, any) {
				return tc.lookupStatus, 0, tc.location
			})
			server.Respond(react, func(map[string]any) (string, int, any) {
				return tc.reactionStatus, tc.retcode, tc.data
			})
			server.Respond(version, func(map[string]any) (string, int, any) {
				return tc.probe, 0, map[string]string{"app_name": tc.app, "app_version": "2.4.2-node", "protocol_version": "v11"}
			})
			params, err := json.Marshal(map[string]string{"message_id": "-42", "emoji_id": tc.emoji})
			if err != nil {
				t.Fatal(err)
			}
			before := len(server.Calls())
			raw, failure := bound.Action(running, ctx, tc.target, "onebot11.add_reaction", 1, params)
			if tc.wantCode == 0 {
				if failure != nil || string(raw) != "null" {
					t.Fatalf("result = %s, failure = %v; want raw null with no failure", raw, failure)
				}
			} else if failure == nil || failure.Code != tc.wantCode {
				t.Fatalf("failure = %v, want %s", failure, tc.wantCode)
			}
			if tc.data != nil && len(raw) != 0 {
				t.Fatalf("malformed reaction leaked as action data: %s", raw)
			}
			calls := server.Calls()[before:]
			if len(calls) != len(tc.wantActions) {
				t.Fatalf("calls = %+v, want %v", calls, tc.wantActions)
			}
			for idx, want := range tc.wantActions {
				if calls[idx].Action != want {
					t.Fatalf("calls = %+v, want %v", calls, tc.wantActions)
				}
			}
			want := map[string]any{"message_id": messageID, "emoji_id": tc.emoji, "set": true}
			if len(calls) >= 2 && !reflect.DeepEqual(calls[1].Params, want) {
				t.Fatalf("reaction = %+v, want %v", calls[1], want)
			}
		})
	}
}
