package httpx

func (this *Server) WithPort(port int) *Server {
	this.config.Port = port
	return this
}
