package middleware

import (
	"net/http"
	"strings"

	"github.com/bzw1204/squirrel/internal/controller/dto"
	"github.com/bzw1204/squirrel/pkg/auth"
	"github.com/bzw1204/squirrel/pkg/config"
	"github.com/bzw1204/squirrel/pkg/errors"
	"github.com/labstack/echo/v5"
)

// JWTAuth JWT认证中间件
func JWTAuth(jwtService *auth.JWTService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			// 从Header获取Token
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, dto.Error[any](errors.CodeUnauthorized, "未提供认证信息"))
			}

			// 解析Bearer Token
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				return c.JSON(http.StatusUnauthorized, dto.Error[any](errors.CodeUnauthorized, "认证格式错误"))
			}

			// 验证Token
			claims, err := jwtService.ValidateToken(parts[1])
			if err != nil {
				if err == auth.ErrExpiredToken {
					return c.JSON(http.StatusUnauthorized, dto.Error[any](errors.CodeUnauthorized, "Token已过期"))
				}
				return c.JSON(http.StatusUnauthorized, dto.Error[any](errors.CodeUnauthorized, "无效的Token"))
			}

			// 将用户信息存入Context
			c.Set("user", claims)
			c.Set("user_id", claims.UserID)
			c.Set("username", claims.Username)

			return next(c)
		}
	}
}

// OptionalJWTAuth 可选JWT认证（兼容旧的密码认证）
func OptionalJWTAuth(cfg *config.Config, jwtService *auth.JWTService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			// 1. 尝试JWT认证
			authHeader := c.Request().Header.Get("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				parts := strings.SplitN(authHeader, " ", 2)
				if len(parts) == 2 {
					if claims, err := jwtService.ValidateToken(parts[1]); err == nil {
						c.Set("user", claims)
						return next(c)
					}
				}
			}

			// 2. 回退到密码认证（向后兼容）
			if cfg.Server.Password != "" {
				pwd := c.QueryParam("pwd")
				if pwd == "" {
					pwd = c.Request().Header.Get("X-API-Password")
				}
				if pwd != "" && pwd != cfg.Server.Password {
					return c.JSON(http.StatusUnauthorized, dto.Error[any](errors.CodeUnauthorized, "密码错误"))
				}
			}

			return next(c)
		}
	}
}
