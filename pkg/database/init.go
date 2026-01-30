package database

import (
	"github.com/bzw1204/squirrel/pkg/config"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Init 根据配置初始化 SQLite 数据库连接，返回 *gorm.DB 与错误
// cfg.Database 为 SQLite 文件路径，为空时使用默认 "squirrel.db"
func Init(cfg config.DatabaseConfig) (*gorm.DB, error) {
	path := cfg.Database
	if path == "" {
		path = "squirrel.db"
	}
	return gorm.Open(sqlite.Open(path), &gorm.Config{})
}
