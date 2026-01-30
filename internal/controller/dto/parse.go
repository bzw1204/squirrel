package dto

import "time"

// ParseRequest 解析请求参数
type ParseRequest struct {
	URL      string `query:"url" form:"url" validate:"required"`           // 视频链接
	Platform string `query:"platform" form:"platform"`                     // 平台标识（可选）
	Timeout  int    `query:"timeout" form:"timeout"`                       // 超时时间（秒）
	MaxRetry int    `query:"max_retry" form:"max_retry"`                   // 最大重试次数
}

// ParseResponse 解析响应
type ParseResponse struct {
	Code    int    `json:"code"`
	Msg     string `json:"msg"`
	URL     string `json:"url,omitempty"`
	From    string `json:"from,omitempty"`     // 解析来源
	Platform string `json:"platform,omitempty"` // 平台标识
}

// ParseAdminRequest 解析器管理请求（创建/更新）
type ParseAdminRequest struct {
	Name         string `json:"name" validate:"required,max=100"`
	URL          string `json:"url" validate:"required,max=500"`
	Type         int    `json:"type" validate:"required,oneof=1 2 3"` // 1=JSON, 2=Web, 3=Cloud
	Platform     string `json:"platform" validate:"max=50"`
	Weight       int    `json:"weight" validate:"min=1,max=99"`
	Tags         string `json:"tags" validate:"max=500"`
	Status       int    `json:"status" validate:"oneof=0 1"`
	Headers      string `json:"headers"`                      // JSON 格式的请求头
	SuccessPath  string `json:"success_path" validate:"max=500"`
	SuccessValue string `json:"success_value" validate:"max=100"`
	URLPath      string `json:"url_path" validate:"max=500"`
}

// ParseListRequest 解析器列表查询参数
type ParseListRequest struct {
	Platform string `query:"platform" form:"platform"` // 平台筛选
	Type     int    `query:"type" form:"type"`         // 类型筛选
	Status   *int   `query:"status" form:"status"`     // 状态筛选
	Page     int    `query:"page" form:"page"`         // 页码
	PageSize int    `query:"page_size" form:"page_size"` // 每页数量
	OrderBy  string `query:"order_by" form:"order_by"` // 排序字段
	Order    string `query:"order" form:"order"`       // 排序方向 (asc/desc)
}

// ParseListResponse 解析器列表响应
type ParseListResponse struct {
	List     []ParseItem `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// ParseItem 解析器项
type ParseItem struct {
	ID            uint       `json:"id"`
	Name          string     `json:"name"`
	URL           string     `json:"url"`
	Type          int        `json:"type"`
	Platform      string     `json:"platform"`
	Weight        int        `json:"weight"`
	Tags          string     `json:"tags"`
	Status        int        `json:"status"`
	Headers       string     `json:"headers"`
	SuccessPath   string     `json:"success_path"`
	SuccessValue  string     `json:"success_value"`
	URLPath       string     `json:"url_path"`
	LastCheckTime *time.Time `json:"last_check_time"`
	LastUsed      *time.Time `json:"last_used"`
	SuccessCount  int        `json:"success_count"`
	FailCount     int        `json:"fail_count"`
	SuccessRate   float64    `json:"success_rate"` // 计算字段：成功率
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// ParseImportRequest 批量导入请求
type ParseImportRequest struct {
	Parsers []ParseAdminRequest `json:"parsers" validate:"required,min=1"`
}

// ParseCheckRequest 健康检查请求
type ParseCheckRequest struct {
	TestURL string `json:"test_url"` // 测试用的视频链接
}

// ParseBatchCheckRequest 批量健康检查请求
type ParseBatchCheckRequest struct {
	Platform string `json:"platform"` // 平台筛选（可选）
	TestURL  string `json:"test_url"` // 测试用的视频链接
}
