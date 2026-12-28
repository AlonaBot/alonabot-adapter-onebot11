package instance

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/client"
	"github.com/coder/websocket"
)

const (
	initialReconnectBackoff = time.Second
	maxReconnectBackoff     = 60 * time.Second
)

var (
	errDisconnected       = errors.New("onebot websocket disconnected")
	errAwaitingConnection = errors.New("waiting for the onebot implementation to connect")
)

// receiveConnection 绑定读取结束与账号复核门禁，防止重连登录前的上报提前交付。
type receiveConnection struct {
	wire     *client.Session
	readDone chan struct{}
	checked  chan struct{} // 登录完成后关闭；交付循环可在关闭后读取 valid。
	valid    bool          // 只由登录方在关闭 checked 前写入，断开后已复核的上报仍可交付。
	ready    bool          // 受实例 mu 保护，仅用于当前连接的平台调用。
}

// newReceiveConnection 在占位前初始化该连接的读取、复核及响应状态。
func (i *instance) newReceiveConnection(conn *websocket.Conn) *receiveConnection {
	return &receiveConnection{wire: client.New(conn, &i.mu, i.config.SafeError, i.config.Redact.Replace), readDone: make(chan struct{}), checked: make(chan struct{})}
}

// startRead 为已占位的连接启动唯一读循环，退出时先清理在途调用。
func (i *instance) startRead(source *receiveConnection) {
	go func() {
		defer close(source.readDone)
		i.readConnection(source)
	}()
}

// maintainConnection 在正向连接断开后退避重连，账号变更时终止实例。
func (i *instance) maintainConnection(source *receiveConnection) {
	defer close(i.done)
	defer i.cancel()
	defer func() {
		i.stopReceive()
		<-source.readDone
		<-i.deliveryDone // 先结束全部交付，再向 Core 报告首个致命故障。
		select {
		case failure := <-i.failures:
			i.reportFailure(failure.Code, failure.Message)
		default:
		}
	}()
	<-source.readDone // 初始连接由 Start 建立，先等其读取与在途调用收尾。
	i.reportConnection(errDisconnected)
	backoff := initialReconnectBackoff
	for waitReconnect(i.receiveCtx, backoff) {
		// 1. 只有这个循环创建新连接；Stop 取消同一个 ctx，覆盖退避和握手。
		conn, err := i.config.Dial(i.receiveCtx)
		if i.receiveCtx.Err() != nil {
			if conn != nil {
				_ = conn.CloseNow()
			}
			return
		}
		if err != nil {
			var public *errcode.Error
			if errors.As(err, &public) && public.Code == errcode.PermissionDenied {
				i.fail(errcode.PermissionDenied, "onebot implementation rejected the access token")
				return
			}
			slog.Warn(fmt.Sprintf("OneBot11 %s websocket reconnect failed: %v", i.id, i.config.SafeError(err)), "instance_id", i.id, "error", i.config.SafeError(err))
			i.reportConnection(err)
			backoff = nextReconnectBackoff(backoff)
			continue
		}

		// 2. 发布连接后立即恢复读取，让登录 API 也通过同一条 echo 通道配对。
		i.mu.Lock()
		if i.receiveCtx.Err() != nil {
			i.mu.Unlock()
			_ = conn.CloseNow()
			return
		}
		source = i.newReceiveConnection(conn)
		i.conn = source
		i.mu.Unlock()
		i.startRead(source)
		account, err := i.login(i.receiveCtx, source)
		if err != nil || i.receiveCtx.Err() != nil || account.ID != i.account.ID {
			_ = conn.CloseNow()
			<-source.readDone
			close(source.checked) // 失败连接的 valid 保持 false，其排队上报直接丢弃。
			if i.receiveCtx.Err() != nil {
				return
			}
			if err != nil {
				slog.Warn(fmt.Sprintf("OneBot11 %s reconnect login failed: %v", i.id, i.config.SafeError(err)), "instance_id", i.id, "error", i.config.SafeError(err))
				i.reportConnection(err)
				backoff = nextReconnectBackoff(backoff)
				continue
			}
			i.fail(errcode.FailedPrecondition, "onebot account changed")
			return
		}

		// 3. 身份复核成功后恢复初始退避；不重放旧连接的任何请求。
		i.publishLogin(source, account)
		source.valid = true
		close(source.checked)
		slog.Debug("reconnected onebot websocket", "adapter_instance_id", i.id, "url", i.config.SafeURL)
		i.reportConnection(nil)
		backoff = initialReconnectBackoff
		<-source.readDone
		i.reportConnection(errDisconnected)
	}
}

// publishLogin 只开放通过复核且仍占位的连接，不影响旧来源已复核的上报。
func (i *instance) publishLogin(source *receiveConnection, account adapter.Account) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.conn != source || i.receiveCtx.Err() != nil {
		return
	}
	source.ready = true
	if i.config.Mode == reverseMode {
		i.displayName = account.DisplayName
	}
}

func (i *instance) fail(code errcode.Code, message string) {
	select { // 队列保留首个故障，接收与交付同时发现问题时也只报告一次。
	case i.failures <- &errcode.Error{Code: code, Message: message}:
	default:
	}
	i.stopReceive()
}

func (i *instance) reportFailure(code errcode.Code, message string) {
	if err := i.core.ReportFailure(i.ctx, &errcode.Error{Code: code, Message: message}); err != nil {
		slog.Error(fmt.Sprintf("OneBot11 %s failure report to Core failed: %v", i.id, i.config.SafeError(err)), "instance_id", i.id, "error", i.config.SafeError(err))
	}
}

// reportConnection 向 Core 报告平台连接中断的原因，nil 表示已恢复；停止接收后不再报告。
func (i *instance) reportConnection(cause error) {
	if i.receiveCtx.Err() != nil {
		return
	}
	var safe *errcode.Error
	if cause != nil {
		message := i.config.SafeError(cause).Error()
		var public *errcode.Error
		if errors.As(cause, &public) {
			message = strings.TrimPrefix(message, public.Code.String()+": ") // 界面只展示原因，错误码单独传递。
		}
		safe = errcode.Unavailable.New(message)
	}
	if err := i.core.ReportConnection(i.receiveCtx, safe); err != nil && i.receiveCtx.Err() == nil {
		slog.Warn(fmt.Sprintf("OneBot11 %s connection state report to Core failed: %v", i.id, i.config.SafeError(err)), "instance_id", i.id, "error", i.config.SafeError(err))
	}
}

func waitReconnect(ctx context.Context, backoff time.Duration) bool {
	if ctx.Err() != nil {
		return false
	}
	timer := time.NewTimer(backoff)
	defer timer.Stop()
	select { // Stop 必须能立即结束退避，无需等待计时器。
	case <-ctx.Done():
		return false
	case <-timer.C:
		return ctx.Err() == nil
	}
}

func nextReconnectBackoff(current time.Duration) time.Duration {
	return min(current*2, maxReconnectBackoff)
}
