package database

import (
	"time"
)

type User struct {
	ID        int       `gorm:"primaryKey"`
	Username  string    `gorm:"not null;unique"`
	Password  string    `gorm:"not null"`
	NickName  string    `gorm:"not null;unique"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

type AppType int

const (
	AppGet AppType = iota + 1
	AppFox
	AppRJ
	AppQi
)

type App struct {
	ID        int       `gorm:"primaryKey"`
	Name      string    `gorm:"not null;unique"`
	AppType   AppType   `gorm:"not null;default:1"`
	Site      string    `gorm:"not null;default:''"`
	Url       string    `gorm:"not null;default:''"`
	DataKey   string    `gorm:"not null;default:''"`
	DataIv    string    `gorm:"not null;default:''"`
	Version   string    `gorm:"not null;default:''"`
	UserAgent string    `gorm:"not null;default:''"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (this *App) TableName() string {
	return "apps"
}

// 平台规则
type Platform struct {
	ID        int       `gorm:"primaryKey"`
	Name      string    `gorm:"not null;unique"`
	Rule      string    `gorm:"not null;default:''"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (this *Platform) TableName() string {
	return "platforms"
}

// 解析器规则
type Parse struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Name     string `gorm:"size:100;not null" json:"name"`
	URL      string `gorm:"size:500;not null" json:"url"`
	Type     int    `gorm:"size:1;default:1;index:idx_interface_type" json:"type"`           // 接口类型: 1.json 2.web 3.cloud
	Platform string `gorm:"size:50;index:idx_interface_platform;default:''" json:"platform"` // 支持的平台
	Weight   int    `gorm:"size:2;default:1" json:"weight"`
	Tags     string `gorm:"size:500" json:"tags"`           // 保留用于其他用途，但不用于平台匹配
	Status   int    `gorm:"size:1;default:1" json:"status"` // 1.正常 0.禁用

	// 自定义请求头
	Headers string `gorm:"type:text" json:"headers"` // 自定义请求头 (JSON字符串)
	// JSON 接口专用字段,用于获取接口响应结果中的成功判断规则和值
	SuccessPath  string `gorm:"size:500;default:'$.code'" json:"success_path"` // 成功判断路径（jsonpath表达式）
	SuccessValue string `gorm:"size:100;default:'0'" json:"success_value"`     // 成功判断值
	URLPath      string `gorm:"size:500;default:'$.url'" json:"url_path"`      // URL提取路径（jsonpath表达式）

	LastCheckTime *time.Time `json:"last_check_time"`
	LastUsed      *time.Time `json:"last_used"`
	SuccessCount  int        `gorm:"default:0" json:"success_count"`
	FailCount     int        `gorm:"default:0" json:"fail_count"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (this *Parse) TableName() string {
	return "parses"
}
