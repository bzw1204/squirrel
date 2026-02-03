package middleware

import (
	"net/http"
	"sync"

	"github.com/bzw1204/squirrel/internal/controller/dto"
	"github.com/bzw1204/squirrel/pkg/errors"
	"github.com/labstack/echo/v5"
	"golang.org/x/time/rate"
)

// RateLimiter 限流器
type RateLimiter struct {
	limiters sync.Map // map[string]*rate.Limiter
	rate     rate.Limit
	burst    int
	mu       sync.Mutex
}

func NewRateLimiter(r rate.Limit, b int) *RateLimiter {
	return &RateLimiter{
		rate:  r,
		burst: b,
	}
}

func (rl *RateLimiter) getLimiter(key string) *rate.Limiter {
	if limiter, ok := rl.limiters.Load(key); ok {
		return limiter.(*rate.Limiter)
	}

	limiter := rate.NewLimiter(rl.rate, rl.burst)
	rl.limiters.Store(key, limiter)
	return limiter
}

// RateLimit 基于IP的限流中间件
func RateLimit(r rate.Limit, b int) echo.MiddlewareFunc {
	limiter := NewRateLimiter(r, b)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			ip := c.RealIP()
			if ip == "" {
				ip = "unknown"
			}

			l := limiter.getLimiter(ip)
			if !l.Allow() {
				return c.JSON(http.StatusTooManyRequests,
					dto.Error[any](errors.CodeTooManyRequests, "请求过于频繁，请稍后再试"))
			}

			return next(c)
		}
	}
}

// RateLimitByUser 基于用户的限流中间件
func RateLimitByUser(r rate.Limit, b int) echo.MiddlewareFunc {
	limiter := NewRateLimiter(r, b)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			username := c.Get("username")
			if username == nil {
				username = c.RealIP()
			}

			key := username.(string)
			l := limiter.getLimiter(key)
			if !l.Allow() {
				return c.JSON(http.StatusTooManyRequests,
					dto.Error[any](errors.CodeTooManyRequests, "操作过于频繁"))
			}

			return next(c)
		}
	}
}
