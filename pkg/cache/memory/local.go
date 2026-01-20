package memory

import (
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
