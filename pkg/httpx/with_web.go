package httpx

func (this *Server) WithWebRoot(path string) *Server {
	this.echo.Static("/", path)
	return this
}
