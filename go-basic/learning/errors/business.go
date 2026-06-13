// errors/business.go
package errors

import "strings"

// 预定义业务错误
var (
	ErrInvalidInput = New(ErrorTypeInvalidInput, "invalid input")
	ErrNotFound     = New(ErrorTypeNotFound, "resource not found")
	ErrUnauthorized = New(ErrorTypeUnauthorized, "unauthorized access")
	ErrInternal     = New(ErrorTypeInternal, "internal server error")
	ErrTimeout      = New(ErrorTypeTimeout, "request timeout")
	ErrConflict     = New(ErrorTypeConflict, "resource conflict")
)

// 快捷包装方法
func WrapInvalidInput(err error, msg ...string) *Error {
	return wrapWithMessage(ErrInvalidInput, err, msg...)
}

func WrapNotFound(err error, msg ...string) *Error {
	return wrapWithMessage(ErrNotFound, err, msg...)
}

func WrapInternal(err error, msg ...string) *Error {
	return wrapWithMessage(ErrInternal, err, msg...)
}

func wrapWithMessage(base *Error, err error, msg ...string) *Error {
	message := base.Message
	if len(msg) > 0 {
		message = strings.Join(msg, ": ")
	}
	return Wrap(err, base.Type, message)
}
