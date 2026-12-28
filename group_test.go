package onebot11_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11"
	"github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/onebottest"
)

// TestGroupFileChanges 验证两个实现端使用同一公开参数，每次移动只产生一次写入。
func TestGroupFileChanges(t *testing.T) {
	for _, tc := range []struct {
		app, from, to string
		ack           any
	}{
		{"NapCat.Onebot", "current_parent_directory", "target_parent_directory", map[string]bool{"ok": true}},
		{"SnowLuma", "parent_directory", "target_directory", nil},
	} {
		t.Run(tc.app, func(t *testing.T) {
			server := onebottest.NewServer(t, "")
			server.Respond("get_version_info", func(map[string]any) (string, int, any) { return "ok", 0, map[string]string{"app_name": tc.app} })
			server.Respond("move_group_file", func(map[string]any) (string, int, any) { return "ok", 0, tc.ack })
			server.Respond("rename_group_file", func(map[string]any) (string, int, any) { return "ok", 0, map[string]bool{"ok": true} })
			call := startGroupActions(t, server)
			before := len(server.Calls())
			if _, err := call("move_group_file", `{"file_id":"abc","current_parent_directory":"/","target_parent_directory":"folder"}`); err != nil {
				t.Fatal(err)
			}
			if _, err := call("rename_group_file", `{"file_id":"abc","current_parent_directory":"folder","new_name":"new.txt"}`); err != nil {
				t.Fatal(err)
			}
			calls := server.Calls()[before:]
			if len(calls) != 3 || calls[1].Params[tc.from] != "/" || calls[1].Params[tc.to] != "folder" || calls[2].Params["new_name"] != "new.txt" {
				t.Fatalf("unexpected calls: %+v", calls)
			}
			for _, c := range calls[1:] {
				if c.Params["group_id"] != json.Number("9") || c.Params["file_id"] != "abc" {
					t.Fatalf("unexpected target: %+v", c)
				}
			}
		})
	}
}

// TestGroupMemberQueries 验证两种禁言名单投影一致，荣誉查询只面向绑定群。
func TestGroupMemberQueries(t *testing.T) {
	server := onebottest.NewServer(t, "")
	call := startGroupActions(t, server)
	const normalized = `[{"user_id":42,"nickname":"member","shut_up_time":123}]`
	for _, list := range []string{normalized, `[{"uin":"42","nick":"member","shutUpTime":123,"remark":"local"}]`} {
		server.Respond("get_group_shut_list", func(map[string]any) (string, int, any) { return "ok", 0, json.RawMessage(list) })
		if raw, err := call("get_group_shut_list", `{}`); err != nil || string(raw) != normalized {
			t.Fatalf("mute list: %s, %v", raw, err)
		}
	}
	server.Respond("get_group_honor_info", func(args map[string]any) (string, int, any) {
		return "ok", 0, map[string]any{"group_id": args["group_id"], "current_talkative": map[string]string{"user_id": "42"}}
	})
	raw, err := call("get_group_honor_info", `{}`)
	var honor action.GroupHonor
	if err != nil || json.Unmarshal(raw, &honor) != nil || honor.GroupID != 9 || honor.CurrentTalkative == nil || honor.CurrentTalkative.UserID != "42" {
		t.Fatalf("honor: %s, %v", raw, err)
	}
}

// startGroupActions 从公开入口启动正向连接，将所有操作绑定到同一测试群。
func startGroupActions(t *testing.T, server *onebottest.Server) func(string, string) (json.RawMessage, *errcode.Error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	bound := adapter.Bind(onebot11.New())
	if _, err := bound.Freeze(); err != nil {
		t.Fatal(err)
	}
	cfg, err := json.Marshal(map[string]string{"ws_url": server.URL()})
	if err != nil {
		t.Fatal(err)
	}
	const id = "integration"
	running, err := bound.Start(ctx, adapter.StartRequest{InstanceID: id, ConfigJSON: cfg}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := running.Stop(context.Background()); err != nil {
			t.Error(err)
		}
	})
	group := message.SID(id, message.ChatGroup, "9", "")
	return func(name, params string) (json.RawMessage, *errcode.Error) {
		return bound.Action(running, ctx, group, "onebot11."+name, 1, json.RawMessage(params))
	}
}
