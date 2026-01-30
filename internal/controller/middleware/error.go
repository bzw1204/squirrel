package middleware

import (
	"net/http"

	"github.com/bzw1204/squirrel/internal/controller/dto"
	"github.com/bzw1204/squirrel/pkg/logger"
	"github.com/labstack/echo/v5"
)

// ErrorHandler 统一错误处理中间件
func ErrorHandler() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			err := next(c)
			if err != nil {
				// 获取 HTTP 错误
				he, ok := err.(*echo.HTTPError)
				if ok {
					return c.JSON(he.Code, dto.Error[any](he.Code, he.Message))
				}

				// 记录错误日志
				logger.Error("请求处理失败", logger.Err(err))

				// 返回统一的错误响应
				return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "服务器内部错误"))
			}
			return nil
		}
	}
}

// RecoverHandler 恢复中间件，捕获 panic
func RecoverHandler() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			defer func() {
				if r := recover(); r != nil {
					logger.Error("捕获到 panic", logger.Any("panic", r))
					_ = c.JSON(http.StatusInternalServerError, dto.Error[any](500, "服务器内部错误"))
				}
			}()
			return next(c)
		}
	}
}
