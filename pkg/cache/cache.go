package cache

import (
	"context"
	"strings"
	"time"
)

type Cache interface {
	Get(ctx context.Context, key string, dest any) error
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
	Close() error
}

type KeyBuilder interface {
	Build(parts ...string) string
}

// user:profile:123
func DefaultKey(parts ...string) string {
	return strings.Join(parts, ":")
}
