package httpx

import (
	"testing"

	"github.com/bzw1204/squirrel/pkg/logger"
)

func TestServer_Start(t *testing.T) {
	// 初始化 logger（必须，否则 NewServer() 会 panic）
	logger.Init(logger.Config{
		Level:   "info",
		Format:  "json",
		Service: "test-service",
		Env:     "test",
		File:    false,
	})

	server := NewServer()
	server.WithPort(0)
	server.WithEnableLogger(true)
	server.WithRequestLogger(nil)
	server.WithEnableRecover(true)
	server.WithRegisterRoutes(nil)
	server.Start()
}
