// Package onebot11_test 经公开 Adapter 与 onebottest 模拟端验证收发、动作和凭证处理。
//
// recordingCore 记录 SDK 边界的交付与故障；共享启动辅助函数管理实例清理，
// 各测试通过真实 WebSocket 请求检查平台行为。
package onebot11_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11"
	"github.com/AlonaBot/alonabot-adapter-onebot11/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/onebottest"
	"github.com/AlonaBot/alonabot-adapter-onebot11/perm"
)

// recordingCore 的 mu 保护 events；deliveryError 在启动前配置，交付期间只读。
type recordingCore struct {
	adapter.Core
	t             *testing.T
	mu            sync.Mutex
	events        []*msg.Event
	delivered     chan struct{}
	failures      chan *errcode.Error
	deliveryError error
}

// newRecordingCore 创建由测试消费交付和故障通知的 Core 记录器。
func newRecordingCore(t *testing.T) *recordingCore {
	return &recordingCore{t: t, delivered: make(chan struct{}, 16), failures: make(chan *errcode.Error, 2)}
}

// Emit 记录一次交付并通知测试；第二次返回未接受，验证 Adapter 继续消费后续上报。
func (c *recordingCore) Emit(_ context.Context, event *msg.Event, options ...adapter.EmitOption) (bool, error) {
	if len(options) != 0 {
		c.t.Errorf("unexpected emit options: %v", options)
	}
	c.mu.Lock()
	c.events = append(c.events, event)
	count := len(c.events)
	c.mu.Unlock()
	c.delivered <- struct{}{}
	return count != 2, c.deliveryError
}

// ReportFailure 将实例故障交给测试，测试负责读取。
func (c *recordingCore) ReportFailure(_ context.Context, failure *errcode.Error) error {
	c.failures <- failure
	return nil
}

// ReportConnection 忽略连接状态，由接收结果判断是否恢复。
func (c *recordingCore) ReportConnection(context.Context, *errcode.Error) error { return nil }

// snapshot 在锁内复制交付序列，事件在交付后保持只读。
func (c *recordingCore) snapshot() []*msg.Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]*msg.Event(nil), c.events...)
}

// startRequest 将模拟端地址和凭证编码为公开实例启动请求。
func startRequest(t *testing.T, server *onebottest.Server, token string) adapter.StartRequest {
	t.Helper()
	config, err := json.Marshal(map[string]string{"ws_url": server.URL(), "access_token": token})
	if err != nil {
		t.Fatal(err)
	}
	return adapter.StartRequest{InstanceID: "integration", ConfigJSON: config}
}

// runningInstance 保留测试使用的账号、整链发送和只读预检入口。
type runningInstance interface {
	adapter.Instance
	adapter.ChainSender
	CheckMessage(context.Context, string, msg.Chain) (msg.SupportStatus, *errcode.Error)
}

// startInstance 启动公开 Adapter 实例，测试结束时等待全部平台循环退出。
func startInstance(t *testing.T, ctx context.Context, server *onebottest.Server, token string, core *recordingCore) runningInstance {
	t.Helper()
	running, err := onebot11.New().Start(adapter.NewContext(ctx, startRequest(t, server, token), core))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := running.Stop(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return running
}

// waitDelivery 等待一次交付；实例故障或测试取消立即终止等待。
func waitDelivery(t *testing.T, ctx context.Context, core *recordingCore) {
	t.Helper()
	select {
	case <-core.delivered:
	case failure := <-core.failures:
		t.Fatalf("unexpected failure: %v", failure)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

// waitConnections 等待模拟端达到指定连接次数，测试取消时终止等待。
func waitConnections(t *testing.T, ctx context.Context, server *onebottest.Server, count int) {
	t.Helper()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for server.Connections() < count {
		select {
		case <-tick.C:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	if got := server.Connections(); got != count {
		t.Fatalf("connections = %d, want %d", got, count)
	}
}

// TestReceiveLifecycle 验证标准事件、逐条交付与重连账号复核。
func TestReceiveLifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	server := onebottest.NewServer(t, "integration-secret-token")
	server.SetLogin(42, "Alona")
	core := newRecordingCore(t)
	running := startInstance(t, ctx, server, "integration-secret-token", core)
	if got := running.Account(); got != (adapter.Account{ID: "42", DisplayName: "Alona"}) {
		t.Fatalf("account = %+v", got)
	}
	raw := []json.RawMessage{
		json.RawMessage(`{"time":123,"self_id":42,"post_type":"message","message_type":"private","sub_type":"friend","message_id":1,"user_id":7,"sender":{"nickname":"Friend"},"message":[{"type":"text","data":{"text":"hello"}}]}`),
		json.RawMessage(`{"time":123,"self_id":42,"post_type":"message","message_type":"group","message_id":2,"user_id":7,"group_id":9,"sender":{"card":"Owner","nickname":"fallback","role":"owner"},"message":[{"type":"at","data":{"qq":"42"}}]}`),
		json.RawMessage(`{"time":123,"self_id":42,"post_type":"message","message_type":"group","sub_type":"anonymous","message_id":3,"user_id":80000000,"group_id":9,"sender":{"nickname":"anonymous"},"message":[{"type":"image","data":{"file":"image"}}]}`),
		json.RawMessage(`{"time":123,"self_id":42,"post_type":"notice","notice_type":"group_recall","group_id":9,"user_id":7,"operator_id":8,"message_id":2}`),
		json.RawMessage(`{"time":123,"self_id":42,"post_type":"notice","notice_type":"group_increase","group_id":9,"user_id":10,"operator_id":8}`),
		json.RawMessage(`{"time":123,"self_id":42,"post_type":"request","request_type":"friend","user_id":11}`),
	}
	server.Push(raw...)
	for range 5 {
		waitDelivery(t, ctx, core)
	}
	// 完整比较同时检查 Core 保留字段、可选字段和原始上报。
	want := make([]*msg.Event, 5)
	for n := range want {
		session, chatType := "integration:group:9", msg.ChatGroup
		if n == 0 {
			session, chatType = "integration:private:7", msg.ChatPrivate
		}
		want[n] = &msg.Event{AdapterID: onebot11.AdapterID, AdapterInstanceID: "integration", AccountID: "42",
			Session: session, ChatType: chatType, OccurredAt: time.Unix(123, 0), PlatformPayload: raw[n]}
	}
	chains := []msg.Chain{
		{msg.TextSegment{Text: "hello"}},
		{msg.MentionSegment{ExternalUserID: "42", Display: "Alona"}},
		{msg.Image(msg.MediaSource{Incoming: &msg.IncomingMedia{Token: "image", Readability: msg.Unreadable}})},
	}
	for n := range 3 {
		id := fmt.Sprint(n + 1)
		want[n].Type = "message.created"
		want[n].SourceEventID = id
		want[n].Message = &msg.PlatformMessage{PlatformMessageID: id, Chain: chains[n]}
		want[n].Payload = &msg.CreatedPayload{PlatformMessageID: id, Chain: chains[n], ToMe: n < 2}
	}
	want[0].ChatTitle = "Friend"
	want[0].Actor = &msg.Actor{ExternalUserID: "7", AdapterInstanceID: "integration", DisplayName: "Friend", Permissions: []string{perm.PrivateFriend}}
	want[1].Actor = &msg.Actor{ExternalUserID: "7", AdapterInstanceID: "integration", DisplayName: "Owner", Permissions: []string{perm.GroupOwner}}
	want[3].Type = "message.deleted"
	want[3].Actor = &msg.Actor{ExternalUserID: "8", AdapterInstanceID: "integration"}
	want[3].Payload = &msg.DeletedPayload{PlatformMessageIDs: []string{"2"}}
	want[4].Type = "member.joined"
	want[4].Actor = &msg.Actor{ExternalUserID: "8", AdapterInstanceID: "integration"}
	want[4].Payload = &msg.MemberPayload{MemberExternalUserID: "10"}
	got := core.snapshot()
	if len(got) != len(want) {
		t.Fatalf("events = %d, want %d", len(got), len(want))
	}
	for n := range want {
		if !reflect.DeepEqual(got[n], want[n]) {
			t.Errorf("event %d:\ngot %v\nwant %v", n, got[n], want[n])
		}
	}
	server.Disconnect()
	waitConnections(t, ctx, server, 2)
	next := json.RawMessage(`{"time":124,"self_id":42,"post_type":"message","message_type":"private","sub_type":"friend","message_id":4,"user_id":7,"sender":{"nickname":"Friend"},"message":[]}`)
	server.Push(next)
	waitDelivery(t, ctx, core)
	got = core.snapshot()
	if len(got) != 6 || got[5].SourceEventID != "4" || !bytes.Equal(got[5].PlatformPayload, next) {
		t.Fatalf("events after reconnect: %v", got)
	}
	server.SetLogin(99, "Other")
	server.Disconnect()
	select {
	case failure := <-core.failures:
		if failure.Code != errcode.FailedPrecondition || failure.Message != "onebot account changed" {
			t.Fatalf("failure = %v", failure)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := running.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if len(core.snapshot()) != 6 || len(core.failures) != 0 || server.Connections() != 3 {
		t.Fatal("unexpected repeated delivery, failure or connection")
	}
}

// TestCredentialRedaction 验证握手、登录与交付错误中的凭证脱敏。
func TestCredentialRedaction(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	const token = "credential-boundary-secret"
	var output bytes.Buffer
	previous, writer, flags := slog.Default(), log.Writer(), log.Flags()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previous); log.SetOutput(writer); log.SetFlags(flags) })
	server := onebottest.NewServer(t, token)
	core := newRecordingCore(t)
	_, err := onebot11.New().Start(adapter.NewContext(ctx, startRequest(t, server, token+"-wrong"), core))
	var public *sdk.Error
	if !errors.As(err, &public) || public.Code != errcode.PermissionDenied || strings.Contains(err.Error(), token) {
		t.Fatalf("unsafe authentication error: %v", err)
	}
	server.Respond("get_login_info", func(map[string]any) (string, int, any) { return "rejected-" + token, 1401, nil })
	_, err = onebot11.New().Start(adapter.NewContext(ctx, startRequest(t, server, token), core))
	if !errors.As(err, &public) || public.Code != errcode.Unavailable || strings.Contains(err.Error(), token) || !strings.Contains(err.Error(), "rejected-") {
		t.Fatalf("unsafe login error: %v", err)
	}
	server.Respond("get_login_info", func(map[string]any) (string, int, any) {
		return "ok", 0, map[string]any{"user_id": 42, "nickname": "Alona"}
	})
	core.deliveryError = errors.New("delivery rejected: " + token)
	running := startInstance(t, ctx, server, token, core)
	server.Push(json.RawMessage(`{"time":123,"self_id":42,"post_type":"message","message_type":"private","message_id":1,"user_id":7,"message":[]}`))
	waitDelivery(t, ctx, core)
	server.Push(json.RawMessage(`{"time":123,"self_id":42,"post_type":"message","message_type":"private","message_id":2,"user_id":7,"message":[]}`))
	waitDelivery(t, ctx, core)
	if err := running.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	// 先等日志所属循环退出，再读取缓冲区，避免与 slog 写入竞争。
	if logs := output.String(); strings.Contains(logs, token) || !strings.Contains(logs, "delivery rejected:") || !strings.Contains(logs, "<redacted>") {
		t.Fatalf("unsafe logs: %s", logs)
	}
}

// TestReceiveMalformedSegment 验证异常片段以原始扩展留在两段文本之间。
func TestReceiveMalformedSegment(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server := onebottest.NewServer(t, "")
	server.SetLogin(42, "Alona")
	core := newRecordingCore(t)
	startInstance(t, ctx, server, "", core)
	raw, _ := message.RawDefinition("segment")
	for index, broken := range []string{
		`{"type":"image","data":{"file":42}}`,
		`{"type":"at","data":{"qq":"invalid"}}`,
		`{"type":"reply","data":{"id":{}}}`,
		`{"type":"image","data":false}`,
	} {
		server.Push(json.RawMessage(fmt.Sprintf(`{"time":123,"self_id":42,"post_type":"message","message_type":"private","message_id":%d,"user_id":7,"message":[{"type":"text","data":{"text":"before"}},%s,{"type":"text","data":{"text":"after"}}]}`, index+1, broken)))
		waitDelivery(t, ctx, core)
		want := msg.Chain{msg.TextSegment{Text: "before"}, raw.Segment(message.RawPayload{Data: broken}), msg.TextSegment{Text: "after"}}
		if got := core.snapshot()[index].Message.Chain; !reflect.DeepEqual(got, want) {
			t.Fatalf("chain = %#v, want %#v", got, want)
		}
	}
}
