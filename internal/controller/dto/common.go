package dto

// Response 通用响应结构
type Response[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
}

// PageResponse 分页响应结构
type PageResponse[T any] struct {
	Code     int    `json:"code"`
	Message  string `json:"message"`
	Data     T      `json:"data,omitempty"`
	Total    int64  `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

// Success 创建成功响应
func Success[T any](data T) *Response[T] {
	return &Response[T]{
		Code:    0,
		Message: "success",
		Data:    data,
	}
}

// Error 创建错误响应
func Error[T any](code int, message string) *Response[T] {
	return &Response[T]{
		Code:    code,
		Message: message,
	}
}

// PageSuccess 创建分页成功响应
func PageSuccess[T any](data T, total int64, page, pageSize int) *PageResponse[T] {
	return &PageResponse[T]{
		Code:     0,
		Message:  "success",
		Data:     data,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
}

// IDRequest 通用 ID 请求
type IDRequest struct {
	ID uint `param:"id" validate:"required"`
}

// Pagination 分页参数
type Pagination struct {
	Page     int `query:"page" form:"page"`
	PageSize int `query:"page_size" form:"page_size"`
}

// WithDefault 设置分页默认值
func (p *Pagination) WithDefault() *Pagination {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 {
		p.PageSize = 20
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}
	return p
}

// Offset 计算偏移量
func (p *Pagination) Offset() int {
	return (p.Page - 1) * p.PageSize
}
