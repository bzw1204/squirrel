package httpx

func (this *Server) WithAddress(address string) *Server {
	this.config.Address = address
	return this
}
