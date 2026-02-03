package metrics

import (
	"github.com/labstack/echo-contrib/echoprometheus"
	"github.com/labstack/echo/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTP 请求总数
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squirrel_http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	// Spider 调用次数
	spiderCallsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squirrel_spider_calls_total",
			Help: "Total number of spider calls",
		},
		[]string{"module", "status"},
	)

	// 缓存命中率
	cacheHitsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squirrel_cache_hits_total",
			Help: "Total number of cache hits",
		},
		[]string{"type"},
	)

	cacheMissesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squirrel_cache_misses_total",
			Help: "Total number of cache misses",
		},
		[]string{"type"},
	)

	// 解析器调用次数
	parserCallsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squirrel_parser_calls_total",
			Help: "Total number of parser calls",
		},
		[]string{"parser", "status"},
	)

	// 数据库查询次数
	dbQueriesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squirrel_db_queries_total",
			Help: "Total number of database queries",
		},
		[]string{"table", "operation"},
	)

	// Spider 池统计
	spiderPoolSize = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "squirrel_spider_pool_size",
			Help: "Current spider pool size",
		},
		[]string{},
	)
)

// RecordHTTPRequest 记录HTTP请求
func RecordHTTPRequest(method, path string, status int) {
	httpRequestsTotal.WithLabelValues(method, path, formatStatus(status)).Inc()
}

// RecordSpiderCall 记录Spider调用
func RecordSpiderCall(module string, success bool) {
	status := "success"
	if !success {
		status = "failure"
	}
	spiderCallsTotal.WithLabelValues(module, status).Inc()
}

// RecordCacheHit 记录缓存命中
func RecordCacheHit(cacheType string) {
	cacheHitsTotal.WithLabelValues(cacheType).Inc()
}

// RecordCacheMiss 记录缓存未命中
func RecordCacheMiss(cacheType string) {
	cacheMissesTotal.WithLabelValues(cacheType).Inc()
}

// RecordParserCall 记录解析器调用
func RecordParserCall(parserName string, success bool) {
	status := "success"
	if !success {
		status = "failure"
	}
	parserCallsTotal.WithLabelValues(parserName, status).Inc()
}

// RecordDBQuery 记录数据库查询
func RecordDBQuery(table, operation string) {
	dbQueriesTotal.WithLabelValues(table, operation).Inc()
}

// SetSpiderPoolSize 设置Spider池大小
func SetSpiderPoolSize(size float64) {
	spiderPoolSize.WithLabelValues().Set(size)
}

// RegisterMetrics 注册Prometheus中间件
func RegisterMetrics(e *echo.Echo) {
	p := echoprometheus.NewMiddleware("squirrel")
	e.Use(p)
}

// formatStatus 格式化HTTP状态码
func formatStatus(status int) string {
	switch {
	case status >= 200 && status < 300:
		return "2xx"
	case status >= 300 && status < 400:
		return "3xx"
	case status >= 400 && status < 500:
		return "4xx"
	case status >= 500:
		return "5xx"
	default:
		return "unknown"
	}
}
