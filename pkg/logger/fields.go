package logger

import "github.com/rs/zerolog"

type Event = zerolog.Event

func Str(key, val string) Field {
	return func(e *Event) {
		e.Str(key, val)
	}
}

func Int(key string, val int) Field {
	return func(e *Event) {
		e.Int(key, val)
	}
}

func Err(err error) Field {
	return func(e *Event) {
		e.Err(err)
	}
}
