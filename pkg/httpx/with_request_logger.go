package httpx

import (
	"github.com/labstack/echo/v5/middleware"
)

func (this *Server) WithRequestLogger(config *middleware.RequestLoggerConfig) *Server {
	if config != nil {
		this.config.RequestLoggerConfig = config
		this.echo.Use(middleware.RequestLoggerWithConfig(*config))
	}
	return this
}
