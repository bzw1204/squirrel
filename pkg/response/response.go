package response

import (
	"fmt"
	"net/http"
)

type R[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
	Total   int64  `json:"total,omitempty"`
}

type PR[T any] struct {
	R[T]
	Total int `json:"total,omitempty"`
}

func Success[T any](data T) *R[T] {
	return &R[T]{
		Code:    http.StatusOK,
		Message: "success",
		Data:    data,
	}
}

func Error[T any](code int, message string) *R[T] {
	return &R[T]{
		Code:    code,
		Message: message,
		Data:    *new(T),
	}
}

func Errorf[T any](code int, format string, args ...any) *R[T] {
	return &R[T]{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
		Data:    *new(T),
	}
}

type Pagination struct {
	Page     int `json:"page" form:"page"`
	PageSize int `json:"page_size" form:"page_size"`
}

func (this *Pagination) WithDefault() *Pagination {
	if this.Page == 0 {
		this.Page = 1
	}
	if this.PageSize == 0 {
		this.PageSize = 10
	}
	return this
}
