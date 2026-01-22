package cachefactory

import (
	"errors"
	"fmt"
	"time"

	"github.com/bzw1204/squirrel/pkg/cache"
	"github.com/bzw1204/squirrel/pkg/cache/memory"
	"github.com/bzw1204/squirrel/pkg/cache/multi"
	rediscache "github.com/bzw1204/squirrel/pkg/cache/redis"
	"github.com/redis/go-redis/v9"
)

type Backend string

const (
	BackendMemory Backend = "memory"
	BackendRedis  Backend = "redis"
	BackendMulti  Backend = "multi"
)

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type Config struct {
	Backend  Backend
	Prefix   string
	LocalTTL time.Duration
	Redis    RedisConfig
}

type Options struct {
	Codec       cache.Codec
	RedisClient *redis.Client
	Local       cache.Cache
	Remote      cache.Cache
}

func New(cfg Config, opts Options) (cache.Cache, error) {
	codec := opts.Codec
	if codec == nil {
		codec = &cache.JSONCodec{}
	}

	switch cfg.Backend {
	case "", BackendMemory:
		return memory.New(codec), nil
	case BackendRedis:
		client, err := redisClient(cfg, opts)
		if err != nil {
			return nil, err
		}
		return rediscache.New(client, codec, cfg.Prefix), nil
	case BackendMulti:
		local := opts.Local
		if local == nil {
			local = memory.New(codec)
		}
		remote := opts.Remote
		if remote == nil {
			client, err := redisClient(cfg, opts)
			if err != nil {
				return nil, err
			}
			remote = rediscache.New(client, codec, cfg.Prefix)
		}
		return multi.New(local, remote, cfg.LocalTTL), nil
	default:
		return nil, fmt.Errorf("cache factory: unsupported backend %q", cfg.Backend)
	}
}

func redisClient(cfg Config, opts Options) (*redis.Client, error) {
	if opts.RedisClient != nil {
		return opts.RedisClient, nil
	}
	if cfg.Redis.Addr == "" {
		return nil, errors.New("cache factory: redis addr is required")
	}
	return redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	}), nil
}
