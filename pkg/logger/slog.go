package logger

import (
	"context"
	"log/slog"

	"github.com/rs/zerolog"
)

// slogHandler 将 slog 输出转换为 zerolog 格式
type slogHandler struct {
	logger zerolog.Logger
}

func (h *slogHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return true
}

func (h *slogHandler) Handle(ctx context.Context, record slog.Record) error {
	var event *zerolog.Event
	switch record.Level {
	case slog.LevelDebug:
		event = h.logger.Debug()
	case slog.LevelInfo:
		event = h.logger.Info()
	case slog.LevelWarn:
		event = h.logger.Warn()
	case slog.LevelError:
		event = h.logger.Error()
	default:
		event = h.logger.Info()
	}

	// 添加所有属性
	record.Attrs(func(a slog.Attr) bool {
		switch a.Value.Kind() {
		case slog.KindString:
			event = event.Str(a.Key, a.Value.String())
		case slog.KindInt64:
			event = event.Int64(a.Key, a.Value.Int64())
		case slog.KindFloat64:
			event = event.Float64(a.Key, a.Value.Float64())
		case slog.KindBool:
			event = event.Bool(a.Key, a.Value.Bool())
		case slog.KindAny:
			event = event.Interface(a.Key, a.Value.Any())
		}
		return true
	})

	// 添加消息
	event.Msg(record.Message)
	return nil
}

func (h *slogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *slogHandler) WithGroup(name string) slog.Handler {
	return h
}
