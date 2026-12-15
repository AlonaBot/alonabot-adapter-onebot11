package onebot11

import (
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/coder/websocket"
)

const reverseWebSocketPath = "/ws/"

// reverseHTTP 校验实例、令牌与账号后，将升级的连接交给该实例的接收循环。
func (a *Adapter) reverseHTTP(w http.ResponseWriter, r *http.Request) {
	// 1. 按实例路由并校验凭证与平台身份，再允许升级 WebSocket。
	id := strings.TrimPrefix(r.URL.Path, reverseWebSocketPath)
	a.mu.Lock()
	i := a.instances[id]
	a.mu.Unlock()
	if i == nil || i.receiveCtx.Err() != nil {
		http.NotFound(w, r)
		return
	}
	provided := r.Header.Get("Authorization")
	if provided == "" {
		provided = r.URL.Query().Get("access_token")
	} else {
		if !strings.HasPrefix(provided, "Bearer ") {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		provided = strings.TrimPrefix(provided, "Bearer ")
	}
	if subtle.ConstantTimeCompare([]byte(provided), []byte(i.config.accessToken)) != 1 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if r.Header.Get("X-Self-ID") != i.account.ID || r.Header.Get("X-Client-Role") != "Universal" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	// 2. 握手和连接占位共用锁，避免两个并发连入都通过空闲检查。
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.receiveCtx.Err() != nil {
		http.NotFound(w, r)
		return
	}
	if i.conn != nil {
		http.Error(w, "conflict", http.StatusConflict)
		return
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	conn.SetReadLimit(-1)
	source := i.newReceiveConnection(conn)
	i.conn = source
	i.incoming <- source // conn 占位保证仅交接一条连接；管理循环接管读取与回收。
}

// maintainReverse 逐条复核被动接入的连接，登录失败后继续等待接入。
func (i *instance) maintainReverse() {
	defer close(i.done)
	defer i.cancel()
	defer func() {
		i.stopReceive()
		<-i.deliveryDone
		select {
		case failure := <-i.failures:
			i.reportFailure(failure.Code, failure.Message)
		default:
		}
	}()
	for {
		var source *receiveConnection
		select { // Stop 取消等待；已交接的连接由 stopReceive 回收。
		case <-i.receiveCtx.Done():
			return
		case source = <-i.incoming:
		}
		// 先启动 echo 读取再复核登录，复核前的上报等待 checked 放行。
		i.startRead(source)
		account, err := i.login(i.receiveCtx, source)
		valid := err == nil && account.ID == i.account.ID
		if valid {
			i.publishLogin(source, account)
		} else {
			if err == nil {
				err = fmt.Errorf("onebot account mismatch: expected %s, received %s", i.account.ID, account.ID)
			}
			slog.Warn("onebot reverse login rejected", "adapter_instance_id", i.id, "error", err)
			if err := source.wire.Conn.CloseNow(); err != nil {
				slog.Debug("rejected onebot websocket close failed", "adapter_instance_id", i.id, "error", i.config.safeError(err))
			}
		}
		source.valid = valid
		close(source.checked)
		<-source.readDone
	}
}
