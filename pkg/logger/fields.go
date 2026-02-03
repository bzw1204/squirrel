package logger

import (
	"time"

	"github.com/rs/zerolog"
)

type Event = zerolog.Event

func Str(key, val string) Field {
	return func(e *Event) {
		e.Str(key, val)
	}
}

// String 是 Str 的别名
func String(key, val string) Field {
	return Str(key, val)
}

func Int(key string, val int) Field {
	return func(e *Event) {
		e.Int(key, val)
	}
}

func Int64(key string, val int64) Field {
	return func(e *Event) {
		e.Int64(key, val)
	}
}

func Float64(key string, val float64) Field {
	return func(e *Event) {
		e.Float64(key, val)
	}
}

func Bool(key string, val bool) Field {
	return func(e *Event) {
		e.Bool(key, val)
	}
}

func Err(err error) Field {
	return func(e *Event) {
		e.Err(err)
	}
}

func Any(key string, val any) Field {
	return func(e *Event) {
		e.Any(key, val)
	}
}

func Dur(key string, val time.Duration) Field {
	return func(e *Event) {
		e.Dur(key, val)
	}
}

func Duration(key string, val time.Duration) Field {
	return Dur(key, val)
}
