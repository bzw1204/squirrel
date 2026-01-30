package controller

import (
	"github.com/bzw1204/squirrel/internal/controller/admin"
	"github.com/bzw1204/squirrel/internal/controller/api"
	"github.com/bzw1204/squirrel/internal/controller/middleware"
	"github.com/bzw1204/squirrel/internal/manager"
	"github.com/bzw1204/squirrel/pkg/config"
	"github.com/labstack/echo/v5"
)

// RegisterRoutes 注册所有路由
func RegisterRoutes(e *echo.Echo, m *manager.Manager, cfg *config.Config) {
	// 注册公开 API（给 TVBox 客户端调用）
	registerPublicAPI(e, m, cfg)

	// 注册管理 API（后台管理）
	registerAdminAPI(e, m, cfg)
}

// registerPublicAPI 注册公开 API
func registerPublicAPI(e *echo.Echo, m *manager.Manager, cfg *config.Config) {
	// API 路由组
	apiGroup := e.Group("/api")

	// 可选认证（如果配置了密码，则需要验证）
	apiGroup.Use(middleware.OptionalAuth(cfg))

	// VOD 模块接口 - /api/vod/:module
	vodAPI := api.NewVodAPI(m)
	vodGroup := apiGroup.Group("/vod")
	vodAPI.RegisterRoutes(vodGroup)

	// 代理接口 - /api/proxy/:module/*
	proxyAPI := api.NewProxyAPI(m)
	proxyGroup := apiGroup.Group("/proxy")
	proxyAPI.RegisterRoutes(proxyGroup)

	// 解析接口 - /api/parse
	parseAPI := api.NewParseAPI(m)
	parseGroup := apiGroup.Group("/parse")
	parseAPI.RegisterRoutes(parseGroup)
}

// registerAdminAPI 注册管理 API
func registerAdminAPI(e *echo.Echo, m *manager.Manager, cfg *config.Config) {
	// 管理 API 路由组
	adminGroup := e.Group("/api/admin")

	// 强制认证
	adminGroup.Use(middleware.ValidatePwd(cfg))

	// 解析器管理 - /api/admin/parse
	parseAdminAPI := admin.NewParseAdminAPI(m)
	parseGroup := adminGroup.Group("/parse")
	parseAdminAPI.RegisterRoutes(parseGroup)

	// 应用源管理 - /api/admin/app
	appAdminAPI := admin.NewAppAdminAPI(m)
	appGroup := adminGroup.Group("/app")
	appAdminAPI.RegisterRoutes(appGroup)

	// 平台规则管理 - /api/admin/platform
	platformAdminAPI := admin.NewPlatformAdminAPI(m)
	platformGroup := adminGroup.Group("/platform")
	platformAdminAPI.RegisterRoutes(platformGroup)
}
