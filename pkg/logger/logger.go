package logger

import (
	"context"
	"log/slog"

	"github.com/rs/zerolog"
)

type Field func(*Event)

type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	Fatal(msg string, fields ...Field)
}

var global Logger

func Init(cfg Config) {
	global = newZeroLogger(cfg)
}

func Ctx(ctx context.Context) Logger {
	return global.(*zeroLogger).WithContext(ctx)
}

func Debug(msg string, fields ...Field) { global.Debug(msg, fields...) }
func Info(msg string, fields ...Field)  { global.Info(msg, fields...) }
func Warn(msg string, fields ...Field)  { global.Warn(msg, fields...) }
func Error(msg string, fields ...Field) { global.Error(msg, fields...) }
func Fatal(msg string, fields ...Field) { global.Fatal(msg, fields...) }

// GetZerolog 获取底层的 zerolog.Logger（用于与第三方库集成，如 Echo）
func GetZerolog() zerolog.Logger {
	return global.(*zeroLogger).getZerolog()
}

// NewSlogHandler 创建 slog.Handler，将 slog 输出转换为 logger 的格式
func NewSlogHandler() slog.Handler {
	return &slogHandler{logger: GetZerolog()}
}
