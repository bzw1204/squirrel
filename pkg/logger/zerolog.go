package logger

import (
	"io"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

type zeroLogger struct {
	log zerolog.Logger
}

/* ---------- 构造 ---------- */

func newZeroLogger(cfg Config) Logger {
	var writers []io.Writer
	writers = append(writers, os.Stdout)

	if cfg.File {
		writers = append(writers, newFileWriter(cfg))
	}

	mw := zerolog.MultiLevelWriter(writers...)

	var out io.Writer = mw
	if cfg.Format == "console" {
		separator := cfg.FieldSeparator
		if separator == "" {
			separator = "=" // 默认使用 = 号
		}

		// 自定义字段名称格式化，添加分隔符
		// FormatFieldName 接收字段名，返回格式化后的字段名（包含分隔符）
		formatFieldName := func(i any) string {
			if key, ok := i.(string); ok {
				return key + separator
			}
			return ""
		}

		out = zerolog.ConsoleWriter{
			Out:             mw,
			TimeFormat:      time.RFC3339,
			FormatFieldName: formatFieldName,
		}
	}

	level := parseLevel(cfg.Level)

	l := zerolog.New(out).
		Level(level).
		With().
		Timestamp().
		Logger()
	l.Info().Str("当前项目", cfg.Service).Str("启动环境", cfg.Env).Msg("Logger initialized")
	return &zeroLogger{log: l}
}

/* ---------- 接口实现（必须完整） ---------- */

func (l *zeroLogger) Debug(msg string, fields ...Field) {
	l.logEvent(l.log.Debug(), msg, fields...)
}

func (l *zeroLogger) Info(msg string, fields ...Field) {
	l.logEvent(l.log.Info(), msg, fields...)
}

func (l *zeroLogger) Warn(msg string, fields ...Field) {
	l.logEvent(l.log.Warn(), msg, fields...)
}

func (l *zeroLogger) Error(msg string, fields ...Field) {
	l.logEvent(l.log.Error(), msg, fields...)
}

func (l *zeroLogger) Fatal(msg string, fields ...Field) {
	l.logEvent(l.log.Fatal(), msg, fields...)
}

func (l *zeroLogger) Infof(msg string, args ...any) {
	l.log.Info().Msgf(msg, args...)
}

func (l *zeroLogger) Warnf(msg string, args ...any) {
	l.log.Warn().Msgf(msg, args...)
}

func (l *zeroLogger) Errorf(msg string, args ...any) {
	l.log.Error().Msgf(msg, args...)
}

func (l *zeroLogger) Fatalf(msg string, args ...any) {
	l.log.Fatal().Msgf(msg, args...)
}

// getZerolog 获取底层的 zerolog.Logger（内部方法）
func (l *zeroLogger) getZerolog() zerolog.Logger {
	return l.log
}

/* ---------- 内部工具 ---------- */

func (l *zeroLogger) logEvent(e *zerolog.Event, msg string, fields ...Field) {
	if e == nil {
		return
	}
	for _, f := range fields {
		f((*Event)(e))
	}
	e.Msg(msg)
}

/* ---------- level ---------- */

func parseLevel(l string) zerolog.Level {
	switch strings.ToLower(l) {
	case "debug":
		return zerolog.DebugLevel
	case "warn", "warning":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	case "fatal":
		return zerolog.FatalLevel
	default:
		return zerolog.InfoLevel
	}
}
