package protocol

import (
	"context"
	"errors"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
)

// CallError 保留请求是否可能写出，发送汇总据此区分拒绝与未知。
type CallError struct {
	Cause     error
	Attempted bool // 请求已进入 WebSocket 写入，写失败也可能被平台接收。
}

// Error 返回原始调用错误文本。
func (e *CallError) Error() string { return e.Cause.Error() }

// Unwrap 保留原始调用错误，供结果汇总判断取消和平台状态。
func (e *CallError) Unwrap() error { return e.Cause }

// PublicError 保留完整诊断文本，将平台错误码、取消和超时映射为协议错误。
func PublicError(err error) *errcode.Error {
	if err == nil {
		return nil
	}
	var public *sdk.Error
	if errors.As(err, &public) {
		return &errcode.Error{Code: public.Code, Message: err.Error()}
	}
	code := errcode.Internal
	if errors.Is(err, context.Canceled) {
		code = errcode.Cancelled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		code = errcode.DeadlineExceeded
	}
	return &errcode.Error{Code: code, Message: err.Error()}
}

// IsUnknown 判断错误是否标记请求可能已写出，但平台执行结果未知。
func IsUnknown(err error) bool {
	var callErr *CallError
	return errors.As(err, &callErr) && callErr.Attempted
}
