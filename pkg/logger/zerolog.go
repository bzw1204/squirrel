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
		out = zerolog.ConsoleWriter{
			Out:        mw,
			TimeFormat: time.RFC3339,
		}
	}

	level := parseLevel(cfg.Level)

	l := zerolog.New(out).
		Level(level).
		With().
		Timestamp().
		Str("service", cfg.Service).
		Str("env", cfg.Env).
		Logger()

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
