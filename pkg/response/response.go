package response

import (
	"fmt"
	"net/http"
)

type R[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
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
