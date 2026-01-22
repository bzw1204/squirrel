package logger

import (
	"context"
	"log/slog"
	"os"

	"github.com/rs/zerolog"
)

type Field func(*Event)

type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Infof(msg string, args ...any)
	Warn(msg string, fields ...Field)
	Warnf(msg string, args ...any)
	Error(msg string, fields ...Field)
	Errorf(msg string, args ...any)
	Fatal(msg string, fields ...Field)
	Fatalf(msg string, args ...any)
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
func Infof(msg string, args ...any)     { global.Infof(msg, args...) }
func Warn(msg string, fields ...Field)  { global.Warn(msg, fields...) }
func Warnf(msg string, args ...any)     { global.Warnf(msg, args...) }
func Error(msg string, fields ...Field) { global.Error(msg, fields...) }
func Errorf(msg string, args ...any)    { global.Errorf(msg, args...) }
func Fatal(msg string, fields ...Field) { global.Fatal(msg, fields...) }
func Fatalf(msg string, args ...any)    { global.Fatalf(msg, args...) }

// GetLogger 获取全局的 logger.Logger 实例
// 如果 logger 未初始化，返回一个默认的 logger 实例（输出到 stdout，info 级别）
func GetLogger() Logger {
	if global == nil {
		// 如果 logger 未初始化，创建一个默认的 logger 实例
		// 这样可以避免 panic，但建议在使用前调用 Init() 进行初始化
		zerologLogger := zerolog.New(os.Stdout).
			Level(zerolog.InfoLevel).
			With().
			Timestamp().
			Logger()
		return &zeroLogger{log: zerologLogger}
	}
	return global
}

// GetZerolog 获取底层的 zerolog.Logger（用于与第三方库集成，如 Echo）
// 如果 logger 未初始化，返回一个默认的 zerolog.Logger（输出到 stdout，info 级别）
func GetZerolog() zerolog.Logger {
	if global == nil {
		// 如果 logger 未初始化，返回一个默认的 zerolog logger
		// 这样可以避免 panic，但建议在使用前调用 Init() 进行初始化
		return zerolog.New(os.Stdout).
			Level(zerolog.InfoLevel).
			With().
			Timestamp().
			Logger()
	}
	return global.(*zeroLogger).getZerolog()
}

// NewSlogHandler 创建 slog.Handler，将 slog 输出转换为 logger 的格式
func NewSlogHandler() slog.Handler {
	return &slogHandler{logger: GetZerolog()}
}
