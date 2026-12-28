package onebot11_test

import (
	"encoding/json"
	"testing"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/onebottest"
)

// TestGroupContent 通过真实动作注册和 WebSocket 核对群归属、精华操作及公告发布和删除。
func TestGroupContent(t *testing.T) {
	server := onebottest.NewServer(t, "")
	call := startGroupActions(t, server)

	server.Respond("get_msg", func(args map[string]any) (string, int, any) {
		return "ok", 0, map[string]any{"message_id": args["message_id"], "message_type": "group", "group_id": 9}
	})
	for _, tc := range []struct {
		name, endpoint, params, result string
	}{
		{"set_essence_msg", "set_essence_msg", `{"message_id":"-42"}`, `null`},
		{"get_essence_msg_list", "get_essence_msg_list", `{}`, `[{"message_id":-42,"sender_id":18,"operator_id":19}]`},
		{"delete_essence_msg", "delete_essence_msg", `{"message_id":"-42"}`, `null`},
		{"send_group_notice", "_send_group_notice", `{"content":"hello"}`, `null`},
		{"get_group_notice", "_get_group_notice", `{}`, `[{"notice_id":"abc","sender_id":19,"publish_time":123,"message":{"text":"hello"}}]`},
		{"delete_group_notice", "_del_group_notice", `{"notice_id":"abc"}`, `null`},
	} {
		server.Respond(tc.endpoint, func(map[string]any) (string, int, any) { return "ok", 0, json.RawMessage(tc.result) })
		raw, failure := call(tc.name, tc.params)
		if failure != nil || string(raw) != tc.result {
			t.Fatalf("%s: %s, %v", tc.name, raw, failure)
		}
		calls := server.Calls()
		last := calls[len(calls)-1]
		if last.Action != tc.endpoint || (last.Params["group_id"] != json.Number("9") && last.Params["message_id"] != json.Number("-42")) {
			t.Fatalf("unexpected call: %+v", last)
		}
	}

	server.Respond("get_msg", func(map[string]any) (string, int, any) {
		return "ok", 0, map[string]any{"message_id": -42, "message_type": "group", "group_id": 10}
	})
	before := len(server.Calls())
	_, failure := call("delete_essence_msg", `{"message_id":"-42"}`)
	if failure == nil || failure.Code != errcode.FailedPrecondition || len(server.Calls()) != before+1 || server.Calls()[before].Action != "get_msg" {
		t.Fatalf("cross-group operation: %v, %+v", failure, server.Calls()[before:])
	}
}
