// Package client 负责 OneBot 11 连接、凭证脱敏、请求应答和媒体下载。
package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
	"github.com/coder/websocket"
)

// Session 持有单条连接的请求状态；mu 与实例共用，登记和断开与连接切换保持原子性。
type Session struct {
	Conn      *websocket.Conn // 与此回执表绑定的 WebSocket；实例只负责读取和关闭。
	mu        *sync.Mutex
	pending   map[string]chan apiResult // 单次回执通道，容量为 1。
	safeError func(error) error         // 脱敏后保留错误匹配关系。
	redact    func(string) string       // 脱敏平台返回的状态和错误文本。
}

// New 初始化连接的回执表并使用实例提供的锁和脱敏函数。
func New(conn *websocket.Conn, mu *sync.Mutex, safeError func(error) error, redact func(string) string) *Session {
	return &Session{Conn: conn, mu: mu, safeError: safeError, redact: redact, pending: make(map[string]chan apiResult)}
}

// SynchronousData 保存同步回执的原始 data；接受异步回执的调用仍使用原结果类型。
type SynchronousData struct {
	Raw json.RawMessage
}

type apiResponse struct {
	Status  string          `json:"status"`
	Retcode *int            `json:"retcode"` // nil 表示缺少字段，区别于成功码 0。
	Data    json.RawMessage `json:"data"`
	Message string          `json:"message"`
	Wording string          `json:"wording"`
}

type apiResult struct {
	response apiResponse
	err      error
}

// RegisterLocked 登记指定序号，返回写出请求并等待回执的调用函数。调用者须持有实例锁，且释放锁后才执行返回的函数。
func (s *Session) RegisterLocked(sequence uint64) func(context.Context, string, any, any) error {
	echo := strconv.FormatUint(sequence, 10)
	response := make(chan apiResult, 1)
	s.pending[echo] = response
	return func(ctx context.Context, action string, params, result any) error {
		defer func() {
			s.mu.Lock()
			delete(s.pending, echo)
			s.mu.Unlock()
		}()
		return s.call(ctx, action, params, result, echo, response)
	}
}

// call 将 action 和 params 写到连接，等待登记的回执并把 data 解码到 result。
func (s *Session) call(ctx context.Context, action string, params, result any, echo string, response <-chan apiResult) error {
	// 1. 编码请求；回执已在实例锁内预先登记。
	request := struct {
		Action string `json:"action"`
		Params any    `json:"params,omitempty"`
		Echo   string `json:"echo"`
	}{action, params, echo}
	raw, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("encode onebot request: %w", s.safeError(err))
	}
	if err := s.Conn.Write(ctx, websocket.MessageText, raw); err != nil {
		if ctx.Err() != nil {
			return &protocol.CallError{Cause: ctx.Err(), Attempted: true}
		}
		return &protocol.CallError{Cause: &errcode.Error{Code: errcode.Unavailable, Message: s.safeError(err).Error()}, Attempted: true}
	}

	// 2. ctx 仅限制本次调用；等待应答期间不会暂停读取其他响应或上报。
	select {
	case <-ctx.Done():
		return &protocol.CallError{Cause: ctx.Err(), Attempted: true}
	case received := <-response:
		if ctx.Err() != nil {
			return &protocol.CallError{Cause: ctx.Err(), Attempted: true}
		}
		return s.decodeResult(action, received, result)
	}
}

// decodeResult 校验平台回执，把平台 data 解码到 result，并区分拒绝和不确定回执。
func (s *Session) decodeResult(action string, received apiResult, result any) error {
	if received.err != nil {
		return &protocol.CallError{Cause: received.err, Attempted: true}
	}
	if received.response.Retcode == nil {
		return &protocol.CallError{Cause: errcode.Unavailable.New("onebot response has no retcode"), Attempted: true}
	}
	if received.response.Status != "failed" && received.response.Status != "ok" && received.response.Status != "async" {
		return &protocol.CallError{Cause: errcode.Unavailable.New("invalid onebot response status " + s.redact(received.response.Status)), Attempted: true}
	}
	syncData, synchronous := result.(*SynchronousData)
	if synchronous {
		if received.response.Status == "async" {
			return &protocol.CallError{Cause: errcode.Unavailable.New("onebot response is not a synchronous confirmation"), Attempted: true}
		}
		result = &syncData.Raw
	}
	if (received.response.Status != "ok" && received.response.Status != "async") || (*received.response.Retcode != 0 && received.response.Status != "async") {
		message := fmt.Sprintf("onebot API %s returned status %q retcode %d", action, received.response.Status, *received.response.Retcode) + " " + received.response.Message + " " + received.response.Wording
		code := errcode.FailedPrecondition
		if protocol.IsActionUnsupported(action, *received.response.Retcode, received.response.Message, received.response.Wording) {
			code = errcode.Unsupported
		}
		if result != nil {
			if err := json.Unmarshal(received.response.Data, result); err != nil {
				return errors.Join(&errcode.Error{Code: code, Message: s.redact(message)}, fmt.Errorf("decode failed API data: %w", s.safeError(err)))
			}
		}
		return &errcode.Error{Code: code, Message: s.redact(message)}
	}

	// NapCat 的 void 写操作会省略 data。Core 要求成功结果是有效 JSON，仅在同步 ok/0 后补为 null。
	if synchronous && len(received.response.Data) == 0 && protocol.IsGroupContentWrite(action) {
		syncData.Raw = json.RawMessage("null")
		return nil
	}

	// 异步发送没有可用消息 ID；动作仍须保留平台 data，包括 null。
	if result == nil {
		return nil
	}
	if received.response.Status == "async" {
		if _, raw := result.(*json.RawMessage); !raw {
			return nil
		}
	}
	if err := json.Unmarshal(received.response.Data, result); err != nil {
		return &protocol.CallError{Cause: fmt.Errorf("decode onebot %s data: %w", action, s.safeError(err)), Attempted: true}
	}
	return nil
}

// Respond 将回执分配给同连接的在途调用；仅在 echo 格式错误时返回错误。
func (s *Session) Respond(rawEcho, raw json.RawMessage) error {
	var echo string
	if err := json.Unmarshal(rawEcho, &echo); err != nil {
		return s.safeError(err)
	}
	var result apiResult
	if err := json.Unmarshal(raw, &result.response); err != nil {
		result.err = &errcode.Error{Code: errcode.Unavailable, Message: s.safeError(err).Error()}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if response, exists := s.pending[echo]; exists {
		delete(s.pending, echo)
		response <- result // 单次发送到容量为 1 的 channel；等待者超时也不会阻塞读循环。
	}
	return nil
}

// FailLocked 向在途调用返回连接故障并清除回执表。调用者须持有实例锁。
func (s *Session) FailLocked(cause error) {
	if len(s.pending) == 0 {
		return
	}
	failure := apiResult{err: &errcode.Error{Code: errcode.Unavailable, Message: s.safeError(cause).Error()}}
	for echo, response := range s.pending {
		response <- failure
		delete(s.pending, echo)
	}
}
