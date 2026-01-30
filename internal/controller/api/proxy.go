package api

import (
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/bzw1204/squirrel/internal/controller/dto"
	"github.com/bzw1204/squirrel/internal/manager"
	"github.com/bzw1204/squirrel/pkg/logger"
	"github.com/labstack/echo/v5"
)

// ProxyAPI 代理 API 处理器
type ProxyAPI struct {
	mgr    *manager.Manager
	client *http.Client
}

// NewProxyAPI 创建代理 API 处理器
func NewProxyAPI(m *manager.Manager) *ProxyAPI {
	return &ProxyAPI{
		mgr: m,
		client: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse // 不自动跟随重定向
			},
		},
	}
}

// RegisterRoutes 注册路由
func (api *ProxyAPI) RegisterRoutes(g *echo.Group) {
	g.GET("/:module/*", api.Handle)
}

// Handle 代理请求处理
func (api *ProxyAPI) Handle(c *echo.Context) error {
	// 获取目标 URL
	targetURL := c.QueryParam("url")
	if targetURL == "" {
		// 从路径参数获取
		path := c.Param("*")
		if path == "" {
			return c.JSON(http.StatusBadRequest, dto.Error[any](400, "缺少目标 URL"))
		}
		targetURL = path
	}

	// 验证 URL
	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "无效的 URL"))
	}

	// 创建代理请求
	req, err := http.NewRequestWithContext(c.Request().Context(), c.Request().Method, targetURL, nil)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "创建请求失败: "+err.Error()))
	}

	// 复制请求头
	for key, values := range c.Request().Header {
		// 跳过某些头部
		if key == "Host" || key == "Connection" {
			continue
		}
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	// 设置默认 User-Agent
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	}

	// 发送请求
	resp, err := api.client.Do(req)
	if err != nil {
		logger.Error("代理请求失败", logger.String("url", targetURL), logger.Err(err))
		return c.JSON(http.StatusBadGateway, dto.Error[any](502, "代理请求失败: "+err.Error()))
	}
	defer resp.Body.Close()

	// 复制响应头
	for key, values := range resp.Header {
		for _, value := range values {
			c.Response().Header().Add(key, value)
		}
	}

	// 设置 CORS 头
	c.Response().Header().Set("Access-Control-Allow-Origin", "*")
	c.Response().Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	c.Response().Header().Set("Access-Control-Allow-Headers", "*")

	// 设置状态码
	c.Response().WriteHeader(resp.StatusCode)

	// 流式传输响应体
	_, err = io.Copy(c.Response(), resp.Body)
	if err != nil {
		logger.Error("代理响应传输失败", logger.Err(err))
	}

	return nil
}
