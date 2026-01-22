package httpx

import "github.com/labstack/echo/v5"

func (this *Server) WithRegisterRoutes(registerFunc func(*echo.Echo)) *Server {
	this.config.RegisterRoutes = registerFunc
	if registerFunc != nil {
		registerFunc(this.echo)
	}
	return this
}
