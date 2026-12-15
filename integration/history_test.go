package onebot11_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/history"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/onebottest"
)

// TestGroupHistoryPagination 通过公开适配器读取两页群历史，验证游标和覆盖范围。
func TestGroupHistoryPagination(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server := onebottest.NewServer(t, "")
	server.SetLogin(42, "Fixture bot")
	server.Respond("get_group_msg_history", func(params map[string]any) (string, int, any) {
		if params["group_id"] != json.Number("9") || params["count"] != json.Number("2") {
			return "failed", 1400, nil
		}
		switch params["message_seq"] {
		case nil:
			return "ok", 0, json.RawMessage(`{"has_more":true,"messages":[
				{"message_id":3,"message_seq":13,"time":103,"self_id":42,"group_id":9,"user_id":7,"message":[]},
				{"message_id":2,"message_seq":12,"time":102,"self_id":42,"group_id":9,"user_id":7,"message":[]}
			]}`)
		case json.Number("12"):
			return "ok", 0, json.RawMessage(`{"has_more":false,"messages":[
				{"message_id":1,"message_seq":11,"time":101,"self_id":42,"group_id":9,"user_id":7,"message":[]}
			]}`)
		default:
			return "failed", 1400, nil
		}
	})

	running := startInstance(t, ctx, server, "", newRecordingCore(t))
	reader, ok := running.(adapter.HistoryReader)
	if !ok || !reader.SupportsHistory(message.ChatGroup) {
		t.Fatal("adapter does not support group history")
	}

	request := history.PullRequest{Session: message.SID("integration", message.ChatGroup, "9", ""), Limit: 2}
	for _, want := range []struct {
		ids      []string
		since    int64
		until    int64
		complete bool
	}{
		{[]string{"3", "2"}, 102, 103, false},
		{[]string{"1"}, 101, 101, true},
	} {
		page, err := reader.PullHistory(ctx, request)
		if err != nil || page == nil || !page.Supported {
			t.Fatalf("PullHistory = %#v, %v; want supported page", page, err)
		}
		var ids []string
		for _, record := range page.Records {
			ids = append(ids, record.PlatformMessageID)
		}
		if !slices.Equal(ids, want.ids) {
			t.Errorf("record IDs = %v; want %v", ids, want.ids)
		}
		if !page.Coverage.Since.Equal(time.Unix(want.since, 0)) ||
			!page.Coverage.Until.Equal(time.Unix(want.until, 0)) || page.Coverage.Complete != want.complete {
			t.Errorf("coverage = %+v; want [%d, %d], complete=%t", page.Coverage, want.since, want.until, want.complete)
		}
		if (page.NextToken == "") != want.complete {
			t.Fatalf("continuation token = %q for complete=%t", page.NextToken, want.complete)
		}
		request.Token = page.NextToken
	}
}
