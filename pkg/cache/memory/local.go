package memory

import (
	"context"
	"sync"
	"time"

	"github.com/bzw1204/squirrel/pkg/cache"
)

type item struct {
	value  []byte
	expire time.Time
}

type MemoryCache struct {
	data  map[string]item
	mu    sync.RWMutex
	codec cache.Codec
}

func New(codec cache.Codec) *MemoryCache {
	if codec == nil {
		codec = &cache.JSONCodec{}
	}
	return &MemoryCache{
		data:  make(map[string]item),
		codec: codec,
	}
}

func (m *MemoryCache) Get(_ context.Context, key string, dest any) error {
	m.mu.RLock()
	it, ok := m.data[key]
	m.mu.RUnlock()
	if !ok {
		return cache.ErrCacheMiss
	}
	if m.expired(it) {
		m.mu.Lock()
		delete(m.data, key)
		m.mu.Unlock()
		return cache.ErrCacheMiss
	}
	return m.codec.Unmarshal(it.value, dest)
}

func (m *MemoryCache) Set(_ context.Context, key string, value any, ttl time.Duration) error {
	b, err := m.codec.Marshal(value)
	if err != nil {
		return err
	}
	expire := time.Time{}
	if ttl > 0 {
		expire = time.Now().Add(ttl)
	}
	m.mu.Lock()
	m.data[key] = item{value: b, expire: expire}
	m.mu.Unlock()
	return nil
}

func (m *MemoryCache) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	delete(m.data, key)
	m.mu.Unlock()
	return nil
}

func (m *MemoryCache) Exists(_ context.Context, key string) (bool, error) {
	m.mu.RLock()
	it, ok := m.data[key]
	m.mu.RUnlock()
	if !ok {
		return false, nil
	}
	if m.expired(it) {
		m.mu.Lock()
		delete(m.data, key)
		m.mu.Unlock()
		return false, nil
	}
	return true, nil
}

func (m *MemoryCache) Close() error {
	m.mu.Lock()
	m.data = make(map[string]item)
	m.mu.Unlock()
	return nil
}

func (m *MemoryCache) expired(it item) bool {
	return !it.expire.IsZero() && time.Now().After(it.expire)
}
