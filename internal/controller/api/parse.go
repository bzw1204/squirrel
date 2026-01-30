package api

import (
	"net/http"

	"github.com/bzw1204/squirrel/internal/controller/dto"
	"github.com/bzw1204/squirrel/internal/manager"
	"github.com/bzw1204/squirrel/internal/service"
	"github.com/labstack/echo/v5"
)

// ParseAPI 解析 API 处理器
type ParseAPI struct {
	mgr       *manager.Manager
	scheduler *service.ParserScheduler
}

// NewParseAPI 创建解析 API 处理器
func NewParseAPI(m *manager.Manager) *ParseAPI {
	return &ParseAPI{
		mgr:       m,
		scheduler: service.NewParserScheduler(m.DB(), m.Cache()),
	}
}

// RegisterRoutes 注册路由
func (api *ParseAPI) RegisterRoutes(g *echo.Group) {
	g.GET("", api.Parse)
	g.POST("", api.Parse)
}

// Parse 解析视频地址
func (api *ParseAPI) Parse(c *echo.Context) error {
	var req dto.ParseRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ParseResponse{
			Code: 400,
			Msg:  "参数解析失败: " + err.Error(),
		})
	}

	// 验证必填参数
	if req.URL == "" {
		return c.JSON(http.StatusBadRequest, dto.ParseResponse{
			Code: 400,
			Msg:  "缺少视频链接参数",
		})
	}

	// 设置默认值
	if req.Timeout <= 0 {
		req.Timeout = 10 // 默认 10 秒超时
	}
	if req.MaxRetry <= 0 {
		req.MaxRetry = 3 // 默认重试 3 次
	}

	// 调用解析调度器
	ctx := c.Request().Context()
	result, err := api.scheduler.Parse(ctx, req.URL, req.Platform, req.Timeout, req.MaxRetry)
	if err != nil {
		return c.JSON(http.StatusOK, dto.ParseResponse{
			Code: 500,
			Msg:  "解析失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.ParseResponse{
		Code:     0,
		Msg:      "success",
		URL:      result.URL,
		From:     result.From,
		Platform: result.Platform,
	})
}
