package httpx

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/bzw1204/squirrel/pkg/logger"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

// Config 服务器配置
type options struct {
	// Port 监听端口，默认 8080
	Port    int
	Address string
	// EnableRequestID 是否启用请求 ID 中间件，nil 表示使用默认值 true
	// 使用 *bool 而不是 bool 的原因：bool 的零值是 false，无法区分"未设置"和"显式禁用"
	// 如果默认值应该是 true（启用），必须使用 *bool 来区分 nil（未设置）和 false（显式禁用）
	EnableRequestID bool
	// EnableRequestLogger 是否启用请求日志中间件，nil 表示使用默认值 true
	EnableRequestLogger bool
	// EnableRecover 是否启用恢复中间件，nil 表示使用默认值 true
	// 注意：Recover 中间件对生产环境至关重要，默认必须启用
	EnableRecover bool
	// RequestLoggerConfig 请求日志配置，如果为 nil 则使用默认配置
	RequestLoggerConfig *middleware.RequestLoggerConfig
	// Middlewares 自定义中间件列表
	Middlewares []echo.MiddlewareFunc
	// ErrorHandler 自定义错误处理器
	ErrorHandler func(c *echo.Context, err error)
	// RegisterRoutes 路由注册函数，在服务器启动前调用
	RegisterRoutes func(*echo.Echo)
	// ReadTimeout HTTP 服务器读取超时，默认 10s
	ReadTimeout time.Duration
	// WriteTimeout HTTP 服务器写入超时，默认 10s
	WriteTimeout time.Duration
	// IdleTimeout HTTP 服务器空闲超时，默认 120s
	IdleTimeout time.Duration
}
type Option func(*options)

func DefaultRequestLoggerConfig() *middleware.RequestLoggerConfig {
	// 使用默认配置
	zerologLogger := logger.GetZerolog()
	return &middleware.RequestLoggerConfig{
		LogStatus:    true,
		LogURI:       true,
		LogMethod:    true,
		LogRemoteIP:  true,
		LogUserAgent: true,
		LogRequestID: true,
		LogLatency:   true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			// 使用 zerolog logger 记录请求日志
			event := zerologLogger.Info()

			// 如果有错误，使用 Error 级别
			if v.Error != nil {
				event = zerologLogger.Error().Err(v.Error)
			}

			// 添加请求字段
			event.
				Str("method", v.Method).
				Str("uri", v.URI).
				Int("status", v.Status).
				Str("remote_ip", v.RemoteIP).
				Str("user_agent", v.UserAgent).
				Dur("latency", v.Latency)

			// 添加 request_id（如果存在）
			if v.RequestID != "" {
				event.Str("request_id", v.RequestID)
			}

			// 输出日志
			event.Msg("request")

			return nil
		},
	}
}

// DefaultConfig 返回默认配置
func DefaultConfig() *options {
	return &options{
		Port:                8080,
		EnableRequestID:     true,
		EnableRequestLogger: true,
		EnableRecover:       true,
		ReadTimeout:         10 * time.Second,
		WriteTimeout:        10 * time.Second,
		IdleTimeout:         120 * time.Second,
		RequestLoggerConfig: DefaultRequestLoggerConfig(),
	}
}

// Server HTTP 服务器封装
type Server struct {
	echo   *echo.Echo
	config *options
	http   *http.Server
	logger logger.Logger
}

// NewServer 创建新的服务器构建者
func NewServer() *Server {
	echo := echo.New()
	// 设置 Echo 的 logger（使用 slog handler 统一日志格式）
	echo.Logger = slog.New(logger.NewSlogHandler())
	return &Server{
		config: DefaultConfig(),
		echo:   echo,
		http: &http.Server{
			Addr:         fmt.Sprintf(":%d", DefaultConfig().Port),
			ReadTimeout:  DefaultConfig().ReadTimeout,
			WriteTimeout: DefaultConfig().WriteTimeout,
			IdleTimeout:  DefaultConfig().IdleTimeout,
			Handler:      echo,
		},
		logger: logger.GetLogger(),
	}
}

func (b *Server) WithOptions(opts ...Option) *Server {
	for _, opt := range opts {
		opt(b.config)
	}
	return b
}

func (this *Server) Start() error {
	if err := this.validate(); err != nil {
		return err
	}
	// 监听端口
	listener, err := net.Listen("tcp", this.config.Address)
	if err != nil {
		return fmt.Errorf("failed to listen on address %s: %w", this.config.Address, err)
	}

	// 获取本机 IP 地址
	localIP := getLocalIP()
	port := this.config.Port
	if port == 0 {
		// 从 Address 中提取端口
		_, portStr, err := net.SplitHostPort(this.config.Address)
		if err == nil {
			fmt.Sscanf(portStr, "%d", &port)
		}
	}

	// 打印启动信息
	logger.Info("Server started",
		logger.Str("local", fmt.Sprintf("http://127.0.0.1:%d", port)),
		logger.Str("network", fmt.Sprintf("http://%s:%d", localIP, port)),
	)

	// 启动服务器
	if err := this.http.Serve(listener); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

func (this *Server) StartAsync() error {
	if err := this.validate(); err != nil {
		return err
	}
	// 监听端口
	listener, err := net.Listen("tcp", this.config.Address)
	if err != nil {
		return fmt.Errorf("failed to listen on address %s: %w", this.config.Address, err)
	}

	// 获取本机 IP 地址
	localIP := getLocalIP()
	port := this.config.Port
	if port == 0 {
		// 从 Address 中提取端口
		_, portStr, err := net.SplitHostPort(this.config.Address)
		if err == nil {
			fmt.Sscanf(portStr, "%d", &port)
		}
	}

	// 打印启动信息
	logger.Info("Server started",
		logger.Str("local", fmt.Sprintf("http://127.0.0.1:%d", port)),
		logger.Str("network", fmt.Sprintf("http://%s:%d", localIP, port)),
	)

	// 在 goroutine 中启动服务器
	go func() {
		if err := this.http.Serve(listener); err != nil && err != http.ErrServerClosed {
			logger.Fatal("failed to start server", logger.Err(err))
		}
	}()

	return nil
}

// Stop 优雅关闭服务器
func (this *Server) Stop(ctx context.Context) error {
	if this.http == nil {
		return nil
	}
	return this.http.Shutdown(ctx)
}

// Close 关闭服务器（立即关闭，实际通过 Shutdown 实现）
func (this *Server) Close() error {
	if this.http == nil {
		return nil
	}
	// Echo v5 没有 Close 方法，使用 Shutdown 立即关闭
	ctx, cancel := context.WithTimeout(context.Background(), 0)
	defer cancel()
	return this.http.Shutdown(ctx)
}

// Echo 获取底层的 Echo 实例（用于高级用法）
func (this *Server) Echo() *echo.Echo {
	return this.echo
}
