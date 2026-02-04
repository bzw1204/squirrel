package middleware

import (
	"github.com/labstack/echo/v5"
)

// CORS 跨域中间件
func CORS(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Response().Header().Set("Access-Control-Allow-Origin", "*")
		c.Response().Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Response().Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		c.Response().Header().Set("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Content-Type")
		c.Response().Header().Set("Access-Control-Allow-Credentials", "true")

		if c.Request().Method == "OPTIONS" {
			return c.NoContent(204)
		}

		return next(c)
	}
}
