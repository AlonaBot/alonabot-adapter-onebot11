package action

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// TestReactionConnection 验证参数先于连接错误，表情写出后确认失败也不会换连接或重试。
func TestReactionConnection(t *testing.T) {
	const (
		instance = "bot"
		account  = "1"
		lookup   = "get_msg"
	)
	group := message.SID(instance, message.ChatGroup, "9", "")
	foreign := message.SID("foreign", message.ChatGroup, "9", "")
	noConnection := errcode.Unavailable.New("onebot connection is closed")
	cases := []struct {
		name, target    string
		emoji, location string
		stopAt          string
		stopError       error
		pinFailure      *errcode.Error
		wantCode        errcode.Code
		wantPins        int
		wantCalls       []string
		wantRaw         string
	}{
		{name: "其他实例先拒绝", target: foreign, emoji: "76", wantCode: errcode.Unsupported},
		{name: "无效编号先拒绝", target: group, emoji: "👍", wantCode: errcode.InvalidArgument},
		{name: "已验证输入但没有连接", target: group, emoji: "76", pinFailure: noConnection, wantCode: errcode.Unavailable, wantPins: 1},
		{name: "消息不属于当前群", target: group, emoji: "76", location: `{"message_id":-42,"message_type":"group","group_id":3}`, wantCode: errcode.FailedPrecondition, wantPins: 1, wantCalls: []string{lookup}},
		{name: "写出后确认取消不重发", target: group, emoji: "76", stopAt: versionInfoAction, stopError: context.Canceled, wantCode: errcode.Cancelled, wantPins: 1, wantCalls: []string{lookup, protocol.SetMessageReactionAction, versionInfoAction}, wantRaw: "null"},
		{name: "写出后确认断线不重发", target: group, emoji: "128077", stopAt: versionInfoAction, stopError: errcode.Unavailable.New("connection is closed"), wantCode: errcode.Unavailable, wantPins: 1, wantCalls: []string{lookup, protocol.SetMessageReactionAction, versionInfoAction}, wantRaw: "null"},
		{name: "同步空回执原样返回", target: group, emoji: "128077", wantPins: 1, wantCalls: []string{lookup, protocol.SetMessageReactionAction, versionInfoAction}, wantRaw: "null"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pins := 0
			var calls []string
			pin := func() (SynchronousCall, *errcode.Error) {
				pins++
				if tc.pinFailure != nil {
					return nil, tc.pinFailure
				}
				return func(_ context.Context, endpoint string, _ any) (json.RawMessage, error) {
					calls = append(calls, endpoint)
					if endpoint == tc.stopAt {
						return nil, tc.stopError
					}
					switch endpoint {
					case lookup:
						if tc.location != "" {
							return json.RawMessage(tc.location), nil
						}
						return json.RawMessage(`{"message_id":-42,"message_type":"group","group_id":9}`), nil
					case protocol.SetMessageReactionAction:
						return json.RawMessage("null"), nil
					case versionInfoAction:
						return json.RawMessage(`{"app_name":"SnowLuma"}`), nil
					default:
						t.Fatalf("未预期的平台请求: %s", endpoint)
						return nil, nil
					}
				}, nil
			}
			raw, failure := setReaction(context.Background(), instance, account, tc.target, obaction.AddReactionParams{MessageID: "-42", EmojiID: tc.emoji}, true, pin)
			if failure == nil && tc.wantCode != 0 || failure != nil && failure.Code != tc.wantCode {
				t.Fatalf("error=%v，期望错误码 %v", failure, tc.wantCode)
			}
			if tc.pinFailure != nil && (failure == nil || failure.Message != "onebot connection is closed") {
				t.Fatalf("没有连接时应保留诊断原文，实际 %#v", failure)
			}
			if pins != tc.wantPins || !slices.Equal(calls, tc.wantCalls) || string(raw) != tc.wantRaw {
				t.Fatalf("固定连接次数=%d，calls=%v，raw=%s；期望 %d，%v，%s", pins, calls, raw, tc.wantPins, tc.wantCalls, tc.wantRaw)
			}
		})
	}
}
