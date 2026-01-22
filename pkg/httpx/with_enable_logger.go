package httpx

import "github.com/labstack/echo/v5/middleware"

func (this *Server) WithEnableLogger(enable bool) *Server {
	this.config.EnableRequestLogger = enable
	if enable {
		this.echo.Use(middleware.RequestLoggerWithConfig(*this.config.RequestLoggerConfig))
	}
	return this
}
