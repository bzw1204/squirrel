package errors

import (
	"errors"
	"fmt"
)

// 业务错误码定义
const (
	CodeSuccess         = 0
	CodeInvalidParam    = 40000
	CodeUnauthorized    = 40100
	CodeForbidden       = 40300
	CodeNotFound        = 40400
	CodeConflict        = 40900
	CodeTooManyRequests = 42900
	CodeInternalError   = 50000
	CodeDatabaseError   = 50001
	CodeCacheError      = 50002
	CodeSpiderError     = 50003
	CodeParserError     = 50004
)

// 预定义错误
var (
	ErrInvalidParam    = New(CodeInvalidParam, "invalid parameter")
	ErrUnauthorized    = New(CodeUnauthorized, "unauthorized")
	ErrForbidden       = New(CodeForbidden, "forbidden")
	ErrNotFound        = New(CodeNotFound, "resource not found")
	ErrConflict        = New(CodeConflict, "resource conflict")
	ErrTooManyRequests = New(CodeTooManyRequests, "too many requests")
	ErrInternalError   = New(CodeInternalError, "internal server error")
	ErrDatabaseError   = New(CodeDatabaseError, "database error")
	ErrCacheError      = New(CodeCacheError, "cache error")
	ErrSpiderError     = New(CodeSpiderError, "spider error")
	ErrParserError     = New(CodeParserError, "parser error")
)

// Error 业务错误
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
	err     error  // 内部错误，不暴露给客户端
}

// New 创建新的业务错误
func New(code int, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

// Error 实现error接口
func (e *Error) Error() string {
	if e.err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.err)
	}
	return e.Message
}

// WithError 包装内部错误
func (e *Error) WithError(err error) *Error {
	e.err = err
	return e
}

// WithDetails 添加详细信息
func (e *Error) WithDetails(details string) *Error {
	e.Details = details
	return e
}

// Unwrap 支持错误链
func (e *Error) Unwrap() error {
	return e.err
}

// Is 判断错误类型
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// GetHTTPStatus 获取对应的HTTP状态码
func (e *Error) GetHTTPStatus() int {
	switch e.Code / 100 {
	case 400:
		return e.Code / 100
	case 500:
		return 500
	default:
		return 500
	}
}

// Wrap 包装标准错误
func Wrap(err error, code int, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
		err:     err,
	}
}

// IsError 判断是否为业务错误
func IsError(err error) bool {
	var e *Error
	return errors.As(err, &e)
}

// GetError 获取业务错误
func GetError(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return nil
}
