package controller

import (
	"github.com/bzw1204/squirrel/internal/controller/admin"
	"github.com/bzw1204/squirrel/internal/controller/api"
	"github.com/bzw1204/squirrel/internal/manager"
	"github.com/bzw1204/squirrel/pkg/config"
	"github.com/labstack/echo/v5"
)

// RegisterRoutes 注册所有路由（兼容旧版本）
func RegisterRoutes(e *echo.Echo, m *manager.Manager, cfg *config.Config) {
	RegisterPublicRoutes(e, m, cfg)
	RegisterAdminRoutes(e, m)
}

// RegisterPublicRoutes 注册公开 API（不包含中间件）
func RegisterPublicRoutes(e *echo.Echo, m *manager.Manager, cfg *config.Config) {
	// VOD 模块接口 - /api/vod/:module
	vodAPI := api.NewVodAPI(m)
	vodGroup := e.Group("/api/vod")
	vodAPI.RegisterRoutes(vodGroup)

	// 代理接口 - /api/proxy/:module/*
	proxyAPI := api.NewProxyAPI(m)
	proxyGroup := e.Group("/api/proxy")
	proxyAPI.RegisterRoutes(proxyGroup)

	// 解析接口 - /api/parse
	parseAPI := api.NewParseAPI(m)
	parseGroup := e.Group("/api/parse")
	parseAPI.RegisterRoutes(parseGroup)
}

// RegisterAdminRoutes 注册管理 API（不包含中间件）
func RegisterAdminRoutes(e *echo.Echo, m *manager.Manager) {
	// 解析器管理 - /api/admin/parse
	parseAdminAPI := admin.NewParseAdminAPI(m)
	parseGroup := e.Group("/api/admin/parse")
	parseAdminAPI.RegisterRoutes(parseGroup)

	// 应用源管理 - /api/admin/app
	appAdminAPI := admin.NewAppAdminAPI(m)
	appGroup := e.Group("/api/admin/app")
	appAdminAPI.RegisterRoutes(appGroup)

	// 平台规则管理 - /api/admin/platform
	platformAdminAPI := admin.NewPlatformAdminAPI(m)
	platformGroup := e.Group("/api/admin/platform")
	platformAdminAPI.RegisterRoutes(platformGroup)
}
