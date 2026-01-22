package httpx

import (
	"testing"
)

func TestServer_Start(t *testing.T) {
	server := NewServer()
	server.WithPort(0)
	server.WithEnableLogger(true)
	server.WithRequestLogger(nil)
	server.WithEnableRecover(true)
	server.WithRegisterRoutes(nil)
	t.Logf("server: %+v", server.config)
	err := server.Start()
	if err != nil {
		t.Fatalf("failed to start server: %v", err)
	}
}
