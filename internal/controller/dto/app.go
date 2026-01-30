package dto

import "time"

// AppRequest 应用源管理请求（创建/更新）
type AppRequest struct {
	Name      string `json:"name" validate:"required,max=100"`
	AppType   int    `json:"app_type" validate:"required,oneof=1 2 3 4"` // 1=Get, 2=Fox, 3=RJ, 4=Qi
	Site      string `json:"site"`
	URL       string `json:"url"`
	DataKey   string `json:"data_key"`
	DataIv    string `json:"data_iv"`
	Version   string `json:"version"`
	UserAgent string `json:"user_agent"`
}

// AppListRequest 应用源列表查询参数
type AppListRequest struct {
	AppType  int    `query:"app_type" form:"app_type"` // 类型筛选
	Page     int    `query:"page" form:"page"`
	PageSize int    `query:"page_size" form:"page_size"`
}

// AppItem 应用源项
type AppItem struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	AppType   int       `json:"app_type"`
	Site      string    `json:"site"`
	URL       string    `json:"url"`
	DataKey   string    `json:"data_key"`
	DataIv    string    `json:"data_iv"`
	Version   string    `json:"version"`
	UserAgent string    `json:"user_agent"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PlatformRequest 平台规则管理请求（创建/更新）
type PlatformRequest struct {
	Name string `json:"name" validate:"required,max=100"`
	Rule string `json:"rule" validate:"required"` // 匹配规则（正则表达式）
}

// PlatformListRequest 平台规则列表查询参数
type PlatformListRequest struct {
	Page     int `query:"page" form:"page"`
	PageSize int `query:"page_size" form:"page_size"`
}

// PlatformItem 平台规则项
type PlatformItem struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Rule      string    `json:"rule"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
