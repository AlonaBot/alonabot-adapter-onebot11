package instance

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/permission/request"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/client"
)

const reverseWebSocketPath = "/ws/"

// reverseInstance 按反向连接路径查找仍在接收的实例。
func (a *Adapter) reverseInstance(path string) *instance {
	a.mu.Lock()
	defer a.mu.Unlock()
	i := a.instances[strings.TrimPrefix(path, reverseWebSocketPath)]
	if i == nil || i.receiveCtx.Err() != nil {
		return nil
	}
	return i
}

// checkReverse 在升级前依次校验实例、平台令牌和账号身份。
func (a *Adapter) checkReverse(_ context.Context, head request.Head) (request.Decision, error) {
	i := a.reverseInstance(head.Path)
	if i == nil {
		return request.Decision{Status: http.StatusNotFound}, nil
	}
	if !i.config.Authorize(head.Header.Get("Authorization"), head.RawQuery) {
		return request.Decision{Status: http.StatusUnauthorized}, nil
	}
	if head.Header.Get("X-Self-ID") != i.account.ID || head.Header.Get("X-Client-Role") != "Universal" {
		return request.Decision{Status: http.StatusForbidden}, nil
	}
	return request.Decision{Allowed: true}, nil
}

// reverseHTTP 将已通过认证的连接交给实例的接收循环。
func (a *Adapter) reverseHTTP(w http.ResponseWriter, r *http.Request) {
	// 1. 认证后实例可能已停止。
	i := a.reverseInstance(r.URL.Path)
	if i == nil {
		http.NotFound(w, r)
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
	conn, err := client.Accept(w, r)
	if err != nil {
		return
	}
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
			i.reportConnection(nil)
		} else {
			if err == nil {
				err = fmt.Errorf("onebot account mismatch: expected %s, received %s", i.account.ID, account.ID)
			}
			slog.Warn(fmt.Sprintf("OneBot11 %s reverse login rejected: %v", i.id, err), "instance_id", i.id, "error", err)
			i.reportConnection(err)
			if err := source.wire.Conn.CloseNow(); err != nil {
				slog.Debug("rejected onebot websocket close failed", "adapter_instance_id", i.id, "error", i.config.SafeError(err))
			}
		}
		source.valid = valid
		close(source.checked)
		<-source.readDone
		if valid {
			i.reportConnection(errAwaitingConnection)
		}
	}
}
