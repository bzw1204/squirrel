package dto

import (
	"strconv"
	"strings"
)

// VodRequest VOD 模块请求参数
// 基于 TVBox T4 标准；Quick/Refresh/Filter/Pg 使用 string 以兼容客户端传 "true"/"false" 或省略
type VodRequest struct {
	// 播放相关
	Play string `query:"play" form:"play"` // 播放链接标识
	Flag string `query:"flag" form:"flag"` // 播放标志

	// 动作类型
	AC     string `query:"ac" form:"ac"`         // 动作类型 (list, detail, action)
	T      string `query:"t" form:"t"`           // 分类 ID
	IDs    string `query:"ids" form:"ids"`       // 详情 ID（逗号分隔）
	Action string `query:"action" form:"action"` // 执行动作名称
	Value  string `query:"value" form:"value"`   // 执行动作值

	// 搜索相关
	WD    string `query:"wd" form:"wd"`       // 搜索关键字
	Quick string `query:"quick" form:"quick"` // 搜索模式（0 普通，1 快速），可传 "true"/"1" 等

	// 分页和筛选（string 避免客户端传 "true" 时 ParseInt 报错）
	Refresh string `query:"refresh" form:"refresh"` // 强制刷新初始化
	Filter  string `query:"filter" form:"filter"`   // 是否开启筛选（默认 1）
	Pg     string `query:"pg" form:"pg"`           // 页码，默认 1
	Ext    string `query:"ext" form:"ext"`          // Base64 编码的 JSON 筛选参数
	Extend string `query:"extend" form:"extend"`   // 扩展参数（直接字符串）

	// 其他
	Do string `query:"do" form:"do"` // 自定义源适配器，默认 ds
}

// parseOptionalInt 解析可选整数字符串，支持 "true"/"false"/"1"/"0"/"" 或数字，空或无效时返回 defaultVal
func parseOptionalInt(s string, defaultVal int) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return defaultVal
	}
	switch strings.ToLower(s) {
	case "true", "1", "yes":
		return 1
	case "false", "0", "no":
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return n
}

// FilterInt 解析 Filter，默认 1
func (r *VodRequest) FilterInt() int { return parseOptionalInt(r.Filter, 1) }

// PgInt 解析 Pg，默认 1
func (r *VodRequest) PgInt() int { return parseOptionalInt(r.Pg, 1) }

// QuickInt 解析 Quick，默认 0
func (r *VodRequest) QuickInt() int { return parseOptionalInt(r.Quick, 0) }

// RefreshInt 解析 Refresh，默认 0
func (r *VodRequest) RefreshInt() int { return parseOptionalInt(r.Refresh, 0) }

// VodResponse VOD 模块响应
type VodResponse struct {
	Type    string      `json:"type,omitempty"`
	Class   []VodClass  `json:"class,omitempty"`
	Filters interface{} `json:"filters,omitempty"`
	List    []VodItem   `json:"list,omitempty"`

	// 分页信息
	Page      int `json:"page,omitempty"`
	PageCount int `json:"pagecount,omitempty"`
	Limit     int `json:"limit,omitempty"`
	Total     int `json:"total,omitempty"`

	// 播放信息
	URL    string      `json:"url,omitempty"`
	Parse  int         `json:"parse,omitempty"`
	Header interface{} `json:"header,omitempty"`
	Danmaku string     `json:"danmaku,omitempty"`
	Format  string     `json:"format,omitempty"`

	// 错误信息
	Code    int    `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// VodClass 分类
type VodClass struct {
	TypeID   interface{} `json:"type_id"`
	TypeName string      `json:"type_name"`
}

// VodItem 视频项
type VodItem struct {
	VodID       interface{} `json:"vod_id"`
	VodName     string      `json:"vod_name"`
	VodPic      string      `json:"vod_pic"`
	VodRemarks  string      `json:"vod_remarks,omitempty"`
	VodYear     string      `json:"vod_year,omitempty"`
	VodArea     string      `json:"vod_area,omitempty"`
	VodActor    string      `json:"vod_actor,omitempty"`
	VodDirector string      `json:"vod_director,omitempty"`
	VodContent  string      `json:"vod_content,omitempty"`
	VodPlayFrom string      `json:"vod_play_from,omitempty"`
	VodPlayURL  string      `json:"vod_play_url,omitempty"`
}
