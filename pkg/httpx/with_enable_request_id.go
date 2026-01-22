package httpx

import "github.com/labstack/echo/v5/middleware"

func (this *Server) WithEnableRequestID(enable bool) *Server {
	this.config.EnableRequestID = enable
	if enable {
		this.echo.Use(middleware.RequestID())
	}
	return this
}
