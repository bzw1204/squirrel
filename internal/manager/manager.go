package manager

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/bzw1204/squirrel/internal/database"
	"github.com/bzw1204/squirrel/pkg/cache"
	"github.com/bzw1204/squirrel/pkg/config"
	"github.com/bzw1204/squirrel/pkg/spider"
	"github.com/bzw1204/squirrel/pkg/spider/app/get"
	"gorm.io/gorm"
)

// Manager 控制器依赖管理器
// 管理数据库、缓存、配置以及 Spider 实例
type Manager struct {
	db      *gorm.DB
	cache   cache.Cache
	cfg     *config.Config
	spiders sync.Map // map[string]spider.Spider - 爬虫实例池
}

// NewManager 创建新的 Manager 实例
func NewManager(db *gorm.DB, c cache.Cache, cfg *config.Config) *Manager {
	return &Manager{
		db:    db,
		cache: c,
		cfg:   cfg,
	}
}

// DB 获取数据库连接
func (m *Manager) DB() *gorm.DB {
	return m.db
}

// Cache 获取缓存实例
func (m *Manager) Cache() cache.Cache {
	return m.cache
}

// Config 获取配置
func (m *Manager) Config() *config.Config {
	return m.cfg
}

// GetSpider 获取 Spider 实例
// module: 模块类型 (app, pan, js, py)
// appID: 应用源 ID
func (m *Manager) GetSpider(ctx context.Context, module string, appID int) (spider.Spider, error) {
	// 生成缓存 key
	key := fmt.Sprintf("%s_%d", module, appID)

	// 尝试从缓存获取
	if s, ok := m.spiders.Load(key); ok {
		return s.(spider.Spider), nil
	}

	// 检查数据库是否初始化
	if m.db == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}

	// 从数据库获取应用源配置
	var app database.App
	if err := m.db.WithContext(ctx).First(&app, appID).Error; err != nil {
		return nil, fmt.Errorf("获取应用源失败: %w", err)
	}

	// 根据类型创建 Spider 实例
	s, err := m.createSpider(module, &app)
	if err != nil {
		return nil, err
	}

	// 缓存实例
	m.spiders.Store(key, s)
	return s, nil
}

// GetSpiderByExt 通过扩展配置获取 Spider 实例
// 用于直接传递 ext 参数的场景
func (m *Manager) GetSpiderByExt(module string, ext string) (spider.Spider, error) {
	// 生成缓存 key（基于 ext 的 hash）
	key := fmt.Sprintf("%s_ext_%s", module, ext)

	// 尝试从缓存获取
	if s, ok := m.spiders.Load(key); ok {
		return s.(spider.Spider), nil
	}

	// 创建 Spider 实例
	s, err := m.createSpiderFromExt(module, ext)
	if err != nil {
		return nil, err
	}

	// 缓存实例
	m.spiders.Store(key, s)
	return s, nil
}

// createSpider 根据模块类型和应用配置创建 Spider 实例
func (m *Manager) createSpider(module string, app *database.App) (spider.Spider, error) {
	// 构建扩展配置
	ext := m.buildSpiderExt(app)

	return m.createSpiderFromExt(module, ext)
}

// createSpiderFromExt 根据模块类型和扩展配置创建 Spider 实例
func (m *Manager) createSpiderFromExt(module string, ext string) (spider.Spider, error) {
	var s spider.Spider

	switch module {
	case "app":
		// 默认使用 AppGet
		s = &get.AppGetSpider{}
	// case "fox":
	// 	s = fox.NewAppFoxSpider()
	// case "qiji":
	// 	s = qiji.NewAppQijiSpider()
	// case "shark":
	// 	s = shark.NewAppSharkSpider()
	default:
		// 默认使用 AppGet
		s = &get.AppGetSpider{}
	}

	// 初始化 Spider
	if err := s.Init(spider.SpiderExt(ext)); err != nil {
		return nil, fmt.Errorf("初始化 Spider 失败: %w", err)
	}

	return s, nil
}

// buildSpiderExt 构建 Spider 扩展配置
func (m *Manager) buildSpiderExt(app *database.App) string {
	extMap := map[string]any{
		"url":     app.Url,
		"site":    app.Site,
		"dataKey": app.DataKey,
		"dataIv":  app.DataIv,
		"version": app.Version,
		"ua":      app.UserAgent,
	}

	ext, _ := json.Marshal(extMap)
	return string(ext)
}

// GetApp 获取应用源配置
func (m *Manager) GetApp(ctx context.Context, id int) (*database.App, error) {
	if m.db == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}
	var app database.App
	if err := m.db.WithContext(ctx).First(&app, id).Error; err != nil {
		return nil, err
	}
	return &app, nil
}

// ListApps 获取应用源列表
func (m *Manager) ListApps(ctx context.Context) ([]database.App, error) {
	if m.db == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}
	var apps []database.App
	if err := m.db.WithContext(ctx).Find(&apps).Error; err != nil {
		return nil, err
	}
	return apps, nil
}

// ClearSpiderCache 清除 Spider 缓存
func (m *Manager) ClearSpiderCache() {
	m.spiders.Range(func(key, value any) bool {
		if s, ok := value.(spider.Spider); ok {
			s.Destroy()
		}
		m.spiders.Delete(key)
		return true
	})
}
