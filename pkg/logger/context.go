package logger

import (
	"context"

	"github.com/rs/zerolog"
)

/* ---------- context key ---------- */

type ctxKey struct{}

/* ---------- 注入字段 ---------- */

func WithRequestID(ctx context.Context, reqID string) context.Context {
	l := zerolog.Ctx(ctx).
		With().
		Str("request_id", reqID).
		Logger()

	return l.WithContext(ctx)
}

/* ---------- Logger from context ---------- */

func (l *zeroLogger) WithContext(ctx context.Context) Logger {
	return &zeroLogger{
		log: *zerolog.Ctx(ctx),
	}
}
