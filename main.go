package main

import (
	"fmt"
	"time"

	"github.com/bzw1204/squirrel/internal/controller"
	"github.com/bzw1204/squirrel/internal/controller/admin"
	"github.com/bzw1204/squirrel/internal/controller/health"
	"github.com/bzw1204/squirrel/internal/controller/middleware"
	internalDb "github.com/bzw1204/squirrel/internal/database"
	"github.com/bzw1204/squirrel/internal/manager"
	"github.com/bzw1204/squirrel/pkg/auth"
	"github.com/bzw1204/squirrel/pkg/cache"
	cachefactory "github.com/bzw1204/squirrel/pkg/cache/factory"
	"github.com/bzw1204/squirrel/pkg/config"
	dbpkg "github.com/bzw1204/squirrel/pkg/database"
	"github.com/bzw1204/squirrel/pkg/httpx"
	"github.com/bzw1204/squirrel/pkg/logger"
	"github.com/bzw1204/squirrel/pkg/metrics"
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

	// 2. 加载并验证配置（支持热更新）
	cfg, err := config.InitConfig("config.yaml")
	if err != nil {
		logger.Fatal("配置加载失败", logger.Err(err))
	}

	// 3. 初始化数据库
	db, err := dbpkg.Init(cfg.Database)
	if err != nil {
		logger.Fatal("failed to init database", logger.Err(err))
	}

	// 3.1 创建默认管理员（如果不存在）
	if err := internalDb.SeedDefaultAdmin(db); err != nil {
		logger.Warn("创建默认管理员失败", logger.Err(err))
	}

	// 4. 初始化缓存
	cacheBackend, err := initCache(cfg)
	if err != nil {
		logger.Fatal("failed to init cache", logger.Err(err))
	}

	// 5. 创建 Manager
	mgr := manager.NewManager(db, cacheBackend, cfg)
	defer mgr.Shutdown()

	// 6. 创建 JWT Service
	jwtSecret := cfg.Server.Password
	if jwtSecret == "" {
		jwtSecret = "squirrel-jwt-secret-key-change-in-production"
	}
	jwtService := auth.NewJWTService(jwtSecret, "squirrel", 24*time.Hour)

	// 7. 创建 Auth API
	authAPI := admin.NewAuthAPI(mgr, jwtService)

	// 7.1 创建 Health API
	healthAPI := health.NewHealthAPI(mgr)

	// 8. 创建 HTTP 服务器
	server := httpx.NewServer().
		WithPort(cfg.Server.Port).
		WithEnableRequestID(true).
		WithEnableLogger(true).
		WithRegisterRoutes(func(e *echo.Echo) {
			// 注册Metrics
			metrics.RegisterMetrics(e)

			// 全局中间件
			e.Use(middleware.CORS)
			e.Use(middleware.RecoverHandler())
			e.Use(middleware.ErrorHandler())

			// 全局限流：每秒100个请求
			e.Use(middleware.RateLimit(100, 200))

			// 静态文件服务
			e.GET("/", func(c *echo.Context) error {
				return c.File("dist/index.html")
			})

			// 健康检查
			healthAPI.RegisterRoutes(e)

			// 认证路由（无需认证）
			authGroup := e.Group("/api/auth")
			authAPI.RegisterRoutes(authGroup)

			// 公开 API 路由（可选认证）
			apiGroup := e.Group("/api")
			apiGroup.Use(middleware.OptionalJWTAuth(cfg, jwtService))
			// 更严格的限流：每秒20个请求
			apiGroup.Use(middleware.RateLimit(20, 40))
			controller.RegisterPublicRoutes(e, mgr, cfg)

			// 管理 API 路由（需要JWT认证 + 用户级限流）
			adminGroup := e.Group("/api/admin")
			adminGroup.Use(middleware.JWTAuth(jwtService))
			adminGroup.Use(middleware.RateLimitByUser(10, 20))
			controller.RegisterAdminRoutes(e, mgr)
		})

	// 9. 启动服务器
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
func loadConfig() (*config.Config, error) {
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

	// 验证配置
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("配置验证失败: %w", err)
	}

	return cfg, nil
}
