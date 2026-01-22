package httpx

import "github.com/bzw1204/squirrel/pkg/logger"

func (this *Server) WithPort(port int) *Server {
	// 校验端口范围（1-65535），只有当 Port > 0 时才校验
	if port > 0 && (port < 1 || port > 65535) {
		this.logger.Error("invalid port", logger.Int("port", port), logger.Str("message", "port must be between 1 and 65535"))
		return this
	}
	this.config.Port = port
	return this
}
