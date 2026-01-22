package multi

import (
	"context"
	"errors"
	"time"

	"github.com/bzw1204/squirrel/pkg/cache"
)

// MultiCache 组合本地与远端缓存，采用本地优先策略。
type MultiCache struct {
	// 本地缓存优先命中，降低远端读压力。
	local cache.Cache
	// 远端缓存作为回源，保证更高命中与完整性。
	remote cache.Cache
	// 本地缓存回填 TTL。
	localTTL time.Duration
}

func New(local cache.Cache, remote cache.Cache, localTTL time.Duration) *MultiCache {
	if localTTL <= 0 {
		localTTL = time.Second * 30
	}
	return &MultiCache{
		local:    local,
		remote:   remote,
		localTTL: localTTL,
	}
}

// Get 先查本地缓存，未命中则回源远端并回填本地。
func (m *MultiCache) Get(ctx context.Context, key string, dest any) error {
	// 先查本地缓存，命中直接返回，避免远端请求。
	if err := m.local.Get(ctx, key, dest); err == nil {
		return nil
	} else if err != cache.ErrCacheMiss {
		return err
	}
	// 本地未命中则查远端，失败直接返回错误。
	if err := m.remote.Get(ctx, key, dest); err != nil {
		return err
	}
	// 远端命中后回填本地，提升后续读取性能。
	_ = m.local.Set(ctx, key, dest, m.localTTL)
	return nil
}

// Set 先写远端，再写本地，保证远端为最终数据源。
func (m *MultiCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	if err := m.remote.Set(ctx, key, value, ttl); err != nil {
		return err
	}
	localTTL := ttl
	if m.localTTL > 0 {
		localTTL = m.localTTL
	}
	_ = m.local.Set(ctx, key, value, localTTL)
	return nil
}

// Delete 同时删除远端和本地。
func (m *MultiCache) Delete(ctx context.Context, key string) error {
	if err := m.remote.Delete(ctx, key); err != nil {
		return err
	}
	return m.local.Delete(ctx, key)
}

// Exists 本地存在直接返回，否则回源远端。
func (m *MultiCache) Exists(ctx context.Context, key string) (bool, error) {
	ok, err := m.local.Exists(ctx, key)
	if err != nil {
		return false, err
	}
	if ok {
		return true, nil
	}
	return m.remote.Exists(ctx, key)
}

// Close 释放本地与远端资源。
func (m *MultiCache) Close() error {
	localErr := m.local.Close()
	remoteErr := m.remote.Close()
	return errors.Join(localErr, remoteErr)
}
