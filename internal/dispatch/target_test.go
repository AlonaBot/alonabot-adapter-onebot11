package dispatch

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

// TestPolicies 验证共用的目标策略始终以 Core 提供的会话为准。
func TestPolicies(t *testing.T) {
	const instance = "bot"
	group := message.SID(instance, message.ChatGroup, "9", "")
	private := message.SID(instance, message.ChatPrivate, "7", "")
	foreign := message.SID("foreign", message.ChatGroup, "9", "")
	base := map[string]any{"group_id": json.Number("100"), "user_id": "123", "file_id": "file"}
	cases := []struct {
		name        string
		policy      Policy
		target      string
		wantCode    errcode.Code
		wantMessage string
		want        map[string]any
	}{
		{name: "群动作覆盖群号", policy: Group, target: group, want: map[string]any{"group_id": json.Number("9"), "user_id": "123", "file_id": "file"}},
		{name: "群动作拒绝私聊", policy: Group, target: private, wantCode: errcode.Unsupported, wantMessage: "action requires group target"},
		{name: "群文件移除用户且覆盖群号", policy: GroupFile, target: group, want: map[string]any{"group_id": json.Number("9"), "file_id": "file"}},
		{name: "私聊文件移除群且覆盖用户", policy: PrivateFile, target: private, want: map[string]any{"user_id": json.Number("7"), "file_id": "file"}},
		{name: "文件类型不匹配", policy: PrivateFile, target: group, wantCode: errcode.InvalidArgument, wantMessage: "file URL action requires matching session"},
		{name: "会话查询不添加参数", policy: Chat, target: group, want: base},
		{name: "会话查询拒绝其他实例", policy: Chat, target: foreign, wantCode: errcode.Unsupported, wantMessage: errcode.Unsupported.New("unsupported onebot target").Error()},
		{name: "账号动作不接受会话", policy: Account, target: group, wantCode: errcode.InvalidArgument, wantMessage: "account action requires empty target"},
		{name: "账号动作保留原参数", policy: Account, want: base},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			params := maps.Clone(base)
			endpoint, failure := tc.policy(instance, tc.target, "endpoint", params)
			if tc.wantCode != 0 {
				if failure == nil || failure.Code != tc.wantCode || failure.Message != tc.wantMessage || endpoint != "" || !maps.Equal(params, base) {
					t.Fatalf("拒绝时 endpoint=%q params=%v error=%#v，期望不改变参数并返回 %v: %q", endpoint, params, failure, tc.wantCode, tc.wantMessage)
				}
				return
			}
			if failure != nil || endpoint != "endpoint" || !maps.Equal(params, tc.want) {
				t.Fatalf("endpoint=%q params=%v error=%v，期望 endpoint 和 %v", endpoint, params, failure, tc.want)
			}
		})
	}
}
