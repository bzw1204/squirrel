package manager

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/bzw1204/squirrel/internal/database"
	"github.com/bzw1204/squirrel/pkg/cache"
	"github.com/bzw1204/squirrel/pkg/logger"
	"github.com/bzw1204/squirrel/pkg/spider"
)

// SpiderCacheItem Spider缓存项
type SpiderCacheItem struct {
	Spider     spider.Spider
	ConfigHash string
	CreatedAt  time.Time
	LastUsed   time.Time
}

// SpiderPool Spider对象池（带过期清理）
type SpiderPool struct {
	items  sync.Map // map[string]*SpiderCacheItem
	mu     sync.RWMutex
	cache  cache.Cache
	ttl    time.Duration
	stopCh chan struct{}
	wg     sync.WaitGroup
}

// NewSpiderPool 创建Spider对象池
func NewSpiderPool(cache cache.Cache, ttl time.Duration) *SpiderPool {
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}

	pool := &SpiderPool{
		cache:  cache,
		ttl:    ttl,
		stopCh: make(chan struct{}),
	}

	// 启动清理协程
	pool.wg.Add(1)
	go pool.cleanupLoop()

	return pool
}

// Get 获取或创建Spider实例
func (p *SpiderPool) Get(
	ctx context.Context,
	key string,
	configHash string,
	factory func() (spider.Spider, error),
) (spider.Spider, error) {
	// 1. 尝试从缓存获取
	if item, ok := p.items.Load(key); ok {
		cachedItem := item.(*SpiderCacheItem)

		// 检查配置是否变更
		if cachedItem.ConfigHash == configHash {
			// 更新最后使用时间
			cachedItem.LastUsed = time.Now()

			logger.Debug("spider cache hit",
				logger.String("key", key),
				logger.String("config_hash", configHash))

			return cachedItem.Spider, nil
		}

		// 配置变更，清理旧实例
		logger.Info("spider config changed, recreating",
			logger.String("key", key),
			logger.String("old_hash", cachedItem.ConfigHash),
			logger.String("new_hash", configHash))

		cachedItem.Spider.Destroy()
		p.items.Delete(key)
	}

	// 2. 创建新实例
	s, err := factory()
	if err != nil {
		return nil, err
	}

	// 3. 缓存实例
	now := time.Now()
	p.items.Store(key, &SpiderCacheItem{
		Spider:     s,
		ConfigHash: configHash,
		CreatedAt:  now,
		LastUsed:   now,
	})

	logger.Info("spider instance created",
		logger.String("key", key),
		logger.String("config_hash", configHash))

	return s, nil
}

// Remove 移除指定实例
func (p *SpiderPool) Remove(key string) {
	if item, ok := p.items.LoadAndDelete(key); ok {
		cachedItem := item.(*SpiderCacheItem)
		cachedItem.Spider.Destroy()

		logger.Debug("spider instance removed",
			logger.String("key", key))
	}
}

// Clear 清空所有实例
func (p *SpiderPool) Clear() {
	p.items.Range(func(key, value interface{}) bool {
		item := value.(*SpiderCacheItem)
		item.Spider.Destroy()
		p.items.Delete(key)
		return true
	})

	logger.Info("spider pool cleared")
}

// cleanupLoop 定期清理过期实例
func (p *SpiderPool) cleanupLoop() {
	defer p.wg.Done()

	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.cleanup()
		case <-p.stopCh:
			return
		}
	}
}

func (p *SpiderPool) cleanup() {
	now := time.Now()
	expiredKeys := []interface{}{}

	p.items.Range(func(key, value interface{}) bool {
		item := value.(*SpiderCacheItem)

		// 检查是否过期（超过TTL未使用）
		if now.Sub(item.LastUsed) > p.ttl {
			expiredKeys = append(expiredKeys, key)
		}

		return true
	})

	// 删除过期实例
	for _, key := range expiredKeys {
		if item, ok := p.items.LoadAndDelete(key); ok {
			cachedItem := item.(*SpiderCacheItem)
			cachedItem.Spider.Destroy()

			logger.Info("spider instance expired and removed",
				logger.String("key", fmt.Sprintf("%v", key)),
				logger.Duration("idle_time", now.Sub(cachedItem.LastUsed)))
		}
	}

	if len(expiredKeys) > 0 {
		logger.Info("spider pool cleanup completed",
			logger.Int("removed", len(expiredKeys)))
	}
}

// Stop 停止清理协程
func (p *SpiderPool) Stop() {
	close(p.stopCh)
	p.wg.Wait()
	p.Clear()
}

// Stats 获取统计信息
func (p *SpiderPool) Stats() map[string]interface{} {
	count := 0
	p.items.Range(func(key, value interface{}) bool {
		count++
		return true
	})

	return map[string]interface{}{
		"total_instances": count,
		"ttl_seconds":     p.ttl.Seconds(),
	}
}

// hashConfig 计算配置哈希
func hashConfig(app *database.App) string {
	data := fmt.Sprintf("%s|%s|%s|%s|%s|%s",
		app.Url, app.Site, app.DataKey, app.DataIv, app.Version, app.UserAgent)

	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}
