package onebot11_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/alonabot-adapter-onebot11"
	"github.com/coder/websocket"
)

// TestReverseHandshake 通过独立监听入口验证平台凭证、账号和反向升级。
func TestReverseHandshake(t *testing.T) {
	config := map[string]any{"mode": "reverse", "self_id": "123", "access_token": "platform"}
	bot, err := adapter.NewBot(onebot11.New()).Instance("test", config).DataDir(t.TempDir()).Start(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := bot.Stop(context.Background()); err != nil {
			t.Error(err)
		}
	}()
	server := httptest.NewServer(bot.Handler("management"))
	defer server.Close()
	for _, tc := range []struct {
		path, authorization, account string
		status                       int
	}{
		{"/ws/missing", "", "123", http.StatusNotFound},
		{"/ws/test?access_token=platform", "Bearer wrong", "123", http.StatusUnauthorized},
		{"/ws/test?access_token=platform", "", "456", http.StatusForbidden},
		{"/ws/test", "Bearer platform", "123", http.StatusSwitchingProtocols},
	} {
		headers := http.Header{}
		headers.Set("X-Client-Role", "Universal")
		headers.Set("X-Self-ID", tc.account)
		if tc.authorization != "" {
			headers.Set("Authorization", tc.authorization)
		}
		conn, response, err := websocket.Dial(t.Context(), server.URL+tc.path, &websocket.DialOptions{HTTPHeader: headers})
		if conn != nil {
			if closeErr := conn.CloseNow(); closeErr != nil {
				t.Error(closeErr)
			}
		}
		if response == nil || response.StatusCode != tc.status || (err == nil) != (tc.status == http.StatusSwitchingProtocols) {
			t.Fatalf("%s: want %d, got %v, error %v", tc.path, tc.status, response, err)
		}
	}
}
