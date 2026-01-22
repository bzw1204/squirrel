package httpx

import "github.com/labstack/echo/v5/middleware"

func (this *Server) WithEnableRecover(enable bool) *Server {
	this.config.EnableRecover = enable
	if enable {
		this.echo.Use(middleware.Recover())
	}
	return this
}
