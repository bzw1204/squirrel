package middleware

import (
	"fmt"
	"net/http"

	"github.com/bzw1204/squirrel/internal/controller/dto"
	"github.com/bzw1204/squirrel/pkg/errors"
	"github.com/bzw1204/squirrel/pkg/logger"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

// ErrorHandler 统一错误处理中间件
func ErrorHandler() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			err := next(c)
			if err != nil {
				// 1. 尝试转换为业务错误
				if bizErr := errors.GetError(err); bizErr != nil {
					return handleBusinessError(c, bizErr)
				}

				// 2. Echo内置错误
				if httpErr, ok := err.(*echo.HTTPError); ok {
					return handleEchoError(c, httpErr)
				}

				// 3. 数据库错误
				if err == gorm.ErrRecordNotFound {
					return handleBusinessError(c, errors.ErrNotFound)
				}

				// 4. 未知错误
				return handleUnknownError(c, err)
			}
			return nil
		}
	}
}

func handleBusinessError(c *echo.Context, err *errors.Error) error {
	// 记录错误日志（不含敏感信息）
	logger.Error("business error",
		logger.Int("code", err.Code),
		logger.String("message", err.Message),
		logger.String("path", c.Request().URL.Path),
		logger.String("method", c.Request().Method),
		logger.Err(err),
	)

	// 返回安全的错误信息
	httpStatus := err.GetHTTPStatus()
	return c.JSON(httpStatus, dto.Error[any](err.Code, err.Message))
}

func handleEchoError(c *echo.Context, err *echo.HTTPError) error {
	logger.Error("http error",
		logger.Int("code", err.Code),
		logger.String("message", fmt.Sprintf("%v", err.Message)),
		logger.String("path", c.Request().URL.Path),
	)

	return c.JSON(err.Code, dto.Error[any](err.Code, fmt.Sprintf("%v", err.Message)))
}

func handleUnknownError(c *echo.Context, err error) error {
	// 记录完整错误信息（包含堆栈）
	logger.Error("unknown error",
		logger.String("path", c.Request().URL.Path),
		logger.String("method", c.Request().Method),
		logger.Err(err),
	)

	// 返回通用错误信息（不暴露内部细节）
	return c.JSON(http.StatusInternalServerError,
		dto.Error[any](errors.CodeInternalError, "Internal Server Error"))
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
