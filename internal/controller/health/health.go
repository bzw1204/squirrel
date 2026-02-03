package health

import (
	"net/http"
	"time"

	"github.com/bzw1204/squirrel/internal/controller/dto"
	"github.com/bzw1204/squirrel/internal/manager"
	"github.com/labstack/echo/v5"
)

type HealthAPI struct {
	mgr       *manager.Manager
	startTime time.Time
}

func NewHealthAPI(m *manager.Manager) *HealthAPI {
	return &HealthAPI{
		mgr:       m,
		startTime: time.Now(),
	}
}

func (api *HealthAPI) RegisterRoutes(e *echo.Echo) {
	e.GET("/health", api.Health)
	e.GET("/health/ready", api.Ready)
	e.GET("/health/live", api.Live)
	e.GET("/health/spider-pool", api.SpiderPoolStats)
}

// Health 健康检查（详细信息）
func (api *HealthAPI) Health(c *echo.Context) error {
	status := map[string]interface{}{
		"status":  "healthy",
		"uptime":  time.Since(api.startTime).Seconds(),
		"version": "1.0.0",
	}

	// 检查数据库
	if api.mgr.DB() != nil {
		sqlDB, _ := api.mgr.DB().DB()
		if err := sqlDB.Ping(); err != nil {
			status["database"] = "unhealthy"
			status["status"] = "degraded"
		} else {
			status["database"] = "healthy"
		}
	}

	// 检查缓存
	if api.mgr.Cache() != nil {
		status["cache"] = "healthy"
	}

	// Spider池统计
	if api.mgr.SpiderPool() != nil {
		stats := api.mgr.SpiderPool().Stats()
		status["spider_pool"] = stats
	}

	return c.JSON(http.StatusOK, status)
}

// Ready 就绪检查（K8s readiness probe）
func (api *HealthAPI) Ready(c *echo.Context) error {
	// 检查关键依赖是否就绪
	if api.mgr.DB() == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{
			"status": "not ready",
			"reason": "database not initialized",
		})
	}

	sqlDB, _ := api.mgr.DB().DB()
	if err := sqlDB.Ping(); err != nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{
			"status": "not ready",
			"reason": "database ping failed",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "ready"})
}

// Live 存活检查（K8s liveness probe）
func (api *HealthAPI) Live(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "alive"})
}

// SpiderPoolStats Spider池统计
func (api *HealthAPI) SpiderPoolStats(c *echo.Context) error {
	if api.mgr.SpiderPool() == nil {
		return c.JSON(http.StatusServiceUnavailable,
			dto.Error[any](503, "Spider pool not initialized"))
	}

	stats := api.mgr.SpiderPool().Stats()
	return c.JSON(http.StatusOK, dto.Success(stats))
}

// DBHealth 数据库健康检查
func (api *HealthAPI) DBHealth(c *echo.Context) error {
	if api.mgr.DB() == nil {
		return c.JSON(http.StatusServiceUnavailable,
			dto.Error[any](503, "Database not initialized"))
	}

	sqlDB, _ := api.mgr.DB().DB()
	if err := sqlDB.Ping(); err != nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]interface{}{
			"status": "unhealthy",
			"error":  err.Error(),
		})
	}

	// 获取连接池统计
	dbStats := sqlDB.Stats()

	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":         "healthy",
		"max_open_conns": dbStats.MaxOpenConnections,
		"open_conns":     dbStats.OpenConnections,
		"in_use":         dbStats.InUse,
		"idle":           dbStats.Idle,
		"wait_count":     dbStats.WaitCount,
		"wait_duration":  dbStats.WaitDuration,
	})
}
