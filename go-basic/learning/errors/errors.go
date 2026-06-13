// errors/error.go
package errors

import (
	"fmt"
	"runtime"
)

// 错误类型定义
type ErrorType uint

const (
	ErrorTypeUnknown ErrorType = iota
	ErrorTypeInvalidInput
	ErrorTypeNotFound
	ErrorTypeUnauthorized
	ErrorTypeInternal
	ErrorTypeTimeout
	ErrorTypeConflict
)

// 自定义错误结构
type Error struct {
	Type    ErrorType   // 错误类型
	Code    int64       // 错误码
	Message string      // 用户友好消息
	Err     error       // 原始错误
	Stack   []string    // 调用栈
	Meta    interface{} // 附加元数据
}

// 实现error接口
func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("code : %d, message: %s, error: %v", e.Code, e.Message, e.Err)
	}
	return e.Message
}

// 获取调用栈信息
func captureStack(skip int) []string {
	pc := make([]uintptr, 10)
	n := runtime.Callers(skip+2, pc) // +2跳过当前函数和runtime.Callers
	if n == 0 {
		return nil
	}

	pc = pc[:n]
	frames := runtime.CallersFrames(pc)

	var stack []string
	for {
		frame, more := frames.Next()
		stack = append(stack, fmt.Sprintf("%s:%d %s",
			frame.File, frame.Line, frame.Function))
		if !more {
			break
		}
	}
	return stack
}

// 新建错误
func New(typ ErrorType, msg string) *Error {
	return &Error{
		Type:    typ,
		Message: msg,
		Stack:   captureStack(1),
	}
}

// 包装错误
func Wrap(err error, typ ErrorType, msg string) *Error {
	if err == nil {
		return nil
	}

	// 如果已经是自定义错误，只更新部分信息
	if e, ok := err.(*Error); ok {
		return &Error{
			Type:    typ,
			Message: msg,
			Err:     e,
			Stack:   e.Stack, // 保留原始调用栈
			Meta:    e.Meta,
		}
	}

	return &Error{
		Type:    typ,
		Message: msg,
		Err:     err,
		Stack:   captureStack(1),
	}
}

// 添加元数据
func (e *Error) WithMeta(meta interface{}) *Error {
	e.Meta = meta
	return e
}

// 判断错误类型
func IsType(err error, typ ErrorType) bool {
	if e, ok := err.(*Error); ok {
		return e.Type == typ
	}
	return false
}

// 获取错误链最底层的原始错误
func Unwrap(err error) error {
	if e, ok := err.(*Error); ok {
		return e.Err
	}
	return err
}
