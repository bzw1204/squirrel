package httpx

import "github.com/labstack/echo/v5"

func (this *Server) RegisterRoute(method, path string, handler echo.HandlerFunc, middlewares ...echo.MiddlewareFunc) *Server {
	this.echo.Add(method, path, handler, middlewares...)
	return this
}
