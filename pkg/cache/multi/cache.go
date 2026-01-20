package multi

import (
	"context"
	"time"

	"github.com/bzw1204/squirrel/pkg/cache"
)

type MultiCache struct {
	local  cache.Cache
	remote cache.Cache
}

func (m *MultiCache) Get(ctx context.Context, key string, dest any) error {
	if err := m.local.Get(ctx, key, dest); err == nil {
		return nil
	}
	if err := m.remote.Get(ctx, key, dest); err != nil {
		return err
	}
	_ = m.local.Set(ctx, key, dest, time.Second*30)
	return nil
}
