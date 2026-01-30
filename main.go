package main

import (
	"fmt"
	"net/http"

	"github.com/bzw1204/squirrel/internal/controller"
	"github.com/bzw1204/squirrel/internal/manager"
	"github.com/bzw1204/squirrel/pkg/cache"
	cachefactory "github.com/bzw1204/squirrel/pkg/cache/factory"
	"github.com/bzw1204/squirrel/pkg/config"
	"github.com/bzw1204/squirrel/pkg/database"
	"github.com/bzw1204/squirrel/pkg/httpx"
	"github.com/bzw1204/squirrel/pkg/logger"
	"github.com/labstack/echo/v5"
)

func main() {
	// 1. 初始化日志
	logger.Init(logger.Config{
		Level:   "info",
		Format:  "console",
		Service: "squirrel",
		Env:     "dev",
		File:    false,
	})

	// 2. 加载配置（如果配置文件不存在，使用默认配置）
	cfg := loadConfig()

	// 3. 初始化数据库（可选，如果不需要数据库可以注释掉）
	db, err := database.Init(cfg.Database)
	if err != nil {
		logger.Fatal("failed to init database", logger.Err(err))
	}

	// 4. 初始化缓存（未配置 Redis 时使用内存缓存）
	cacheBackend, err := initCache(cfg)
	if err != nil {
		logger.Fatal("failed to init cache", logger.Err(err))
	}

	// 5. 创建 Controller Manager（传入 db 与 cache，供 VOD/解析等接口使用）
	mgr := manager.NewManager(db, cacheBackend, cfg)

	// 6. 创建 HTTP 服务器
	server := httpx.NewServer().
		WithPort(cfg.Server.Port).
		WithEnableRequestID(true).
		WithEnableLogger(true).
		WithRegisterRoutes(func(e *echo.Echo) {
			// 静态文件服务
			e.GET("/", func(c *echo.Context) error {
				return c.File("dist/index.html")
			})

			// 健康检查
			e.GET("/health", func(c *echo.Context) error {
				return c.JSON(http.StatusOK, map[string]string{
					"status": "ok",
				})
			})

			// 注册所有 API 路由
			controller.RegisterRoutes(e, mgr, cfg)
		})

	// 7. 启动服务器
	logger.Info("Starting squirrel server...")
	if err := server.StartAsync(); err != nil {
		logger.Fatal("failed to start server", logger.Err(err))
	}

	// 保持程序运行
	select {}
}

// initCache 根据配置初始化缓存：未配置 Redis 时使用内存缓存，否则使用 Redis
func initCache(cfg *config.Config) (cache.Cache, error) {
	if cfg == nil || cfg.Redis.Host == "" {
		return cachefactory.New(cachefactory.Config{Backend: cachefactory.BackendMemory}, cachefactory.Options{})
	}
	port := cfg.Redis.Port
	if port <= 0 {
		port = 6379
	}
	addr := fmt.Sprintf("%s:%d", cfg.Redis.Host, port)
	return cachefactory.New(cachefactory.Config{
		Backend: cachefactory.BackendRedis,
		Redis: cachefactory.RedisConfig{
			Addr:     addr,
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.Database,
		},
	}, cachefactory.Options{})
}

// loadConfig 加载配置
func loadConfig() *config.Config {
	// 默认配置
	cfg := &config.Config{
		Server: config.ServerConfig{
			Port:     2622,
			Password: "", // 默认无密码
		},
	}

	// 尝试从文件加载配置
	_, err := config.LoadConfigFromFile("config.yaml", cfg)
	if err != nil {
		// 使用默认配置
		logger.Warn("配置文件加载失败，使用默认配置", logger.Err(err))
	}

	// 确保端口有效
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 2622
	}

	return cfg
}
