package middleware

import (
	"net/http"

	"github.com/bzw1204/squirrel/internal/controller/dto"
	"github.com/bzw1204/squirrel/pkg/config"
	"github.com/labstack/echo/v5"
)

// ValidatePwd 密码验证中间件
// 用于验证 API 访问密码（通过 query 参数 pwd）
func ValidatePwd(cfg *config.Config) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			// 如果未配置密码，则跳过验证
			if cfg.Server.Password == "" {
				return next(c)
			}

			// 获取密码参数
			pwd := c.QueryParam("pwd")
			if pwd == "" {
				pwd = c.Request().Header.Get("X-API-Password")
			}

			// 验证密码
			if pwd != cfg.Server.Password {
				return c.JSON(http.StatusUnauthorized, dto.Error[any](401, "密码错误或未提供"))
			}

			return next(c)
		}
	}
}

// OptionalAuth 可选的密码验证中间件
// 如果提供了密码则验证，否则允许访问
func OptionalAuth(cfg *config.Config) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			// 如果未配置密码，则跳过验证
			if cfg.Server.Password == "" {
				return next(c)
			}

			// 获取密码参数
			pwd := c.QueryParam("pwd")
			if pwd == "" {
				pwd = c.Request().Header.Get("X-API-Password")
			}

			// 如果提供了密码，则验证
			if pwd != "" && pwd != cfg.Server.Password {
				return c.JSON(http.StatusUnauthorized, dto.Error[any](401, "密码错误"))
			}

			return next(c)
		}
	}
}
