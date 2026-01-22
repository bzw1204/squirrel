package httpx

import "github.com/labstack/echo/v5"

func (this *Server) WithUse(middleware ...echo.MiddlewareFunc) *Server {
	this.config.Middlewares = append(this.config.Middlewares, middleware...)
	if len(middleware) > 0 {
		this.echo.Use(middleware...)
	}
	return this
}
