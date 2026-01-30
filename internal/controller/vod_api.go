package controller

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func VodHandler(e *echo.Echo) {
	e.GET("/vod", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"message": "Hello, World!"})
	})
}
