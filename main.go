package main

import (
	"net/http"

	"github.com/bzw1204/squirrel/pkg/httpx"
	"github.com/bzw1204/squirrel/pkg/logger"
	"github.com/labstack/echo/v5"
)

func main() {
	// 初始化 logger（使用 console 格式，非 JSON）
	logger.Init(logger.Config{
		Level:   "info",
		Format:  "console", // 使用 console 格式，非 JSON
		Service: "squirrel",
		Env:     "dev",
		File:    false, // 暂时不写文件
	})

	// 创建 HTTP 服务器（使用构建者模式）
	server := httpx.NewServer().
		WithPort(2622).
		WithEnableRequestID(true).
		WithEnableLogger(true).
		// WithWebRoot("dist").
		WithRegisterRoutes(func(e *echo.Echo) {
			e.GET("/", func(c *echo.Context) error {
				return c.File("dist/index.html")
			})
			e.GET("/hello", func(c *echo.Context) error {
				return c.JSON(http.StatusOK, map[string]string{"message": "Hello, World!"})
			})
		})

	// 异步启动服务器
	if err := server.StartAsync(); err != nil {
		logger.Fatal("failed to start server", logger.Err(err))
	}

	// 保持程序运行
	select {}
}
