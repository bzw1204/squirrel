package redis

import (
	"context"
	"time"

	"github.com/bzw1204/squirrel/pkg/cache"
	"github.com/redis/go-redis/v9"
)

type Cache struct {
	client *redis.Client
	codec  cache.Codec
	prefix string
}

func New(client *redis.Client, codec cache.Codec, prefix string) *Cache {
	return &Cache{
		client: client,
		codec:  codec,
		prefix: prefix,
	}
}

func (c *Cache) key(k string) string {
	return c.prefix + ":" + k
}

func (c *Cache) Get(ctx context.Context, key string, dest any) error {
	val, err := c.client.Get(ctx, c.key(key)).Bytes()
	if err == redis.Nil {
		return cache.ErrCacheMiss
	}
	if err != nil {
		return err
	}
	return c.codec.Unmarshal(val, dest)
}

func (c *Cache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	b, err := c.codec.Marshal(value)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, c.key(key), b, ttl).Err()
}

func (c *Cache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, c.key(key)).Err()
}

func (c *Cache) Exists(ctx context.Context, key string) (bool, error) {
	n, err := c.client.Exists(ctx, c.key(key)).Result()
	return n == 1, err
}

func (c *Cache) Close() error {
	return c.client.Close()
}
