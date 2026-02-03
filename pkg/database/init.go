package database

import (
	"context"
	"fmt"
	"time"

	"github.com/bzw1204/squirrel/internal/database"
	"github.com/bzw1204/squirrel/pkg/config"
	"github.com/bzw1204/squirrel/pkg/logger"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// Init 根据配置初始化 SQLite 数据库连接
func Init(cfg config.DatabaseConfig) (*gorm.DB, error) {
	path := cfg.Database
	if path == "" {
		path = "squirrel.db"
	}

	// 1. 配置GORM日志
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: NewGormLogger(),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	if err != nil {
		return nil, fmt.Errorf("open database failed: %w", err)
	}

	// 2. 自动迁移表结构
	if err := autoMigrate(db); err != nil {
		return nil, fmt.Errorf("auto migrate failed: %w", err)
	}

	// 3. 配置连接池（SQLite特性）
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1) // SQLite建议单连接
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 4. 健康检查
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	logger.Info("Database initialized successfully",
		logger.String("path", path))

	return db, nil
}

func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&database.User{},
		&database.App{},
		&database.Platform{},
		&database.Parse{},
	)
}

// NewGormLogger 创建 GORM 日志适配器
func NewGormLogger() gormlogger.Interface {
	return gormLogger{
		Logger: logger.GetLogger(),
	}
}

type gormLogger struct {
	Logger logger.Logger
}

func (l gormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	return l
}

func (l gormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	l.Logger.Infof(msg, data...)
}

func (l gormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	l.Logger.Warnf(msg, data...)
}

func (l gormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	l.Logger.Errorf(msg, data...)
}

func (l gormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()

	fields := []logger.Field{
		logger.String("sql", sql),
		logger.Int64("rows", rows),
		logger.Duration("elapsed", elapsed),
	}

	if err != nil {
		l.Logger.Error("database query error", append(fields, logger.Err(err))...)
	} else if elapsed > 200*time.Millisecond {
		l.Logger.Warn("slow query", fields...)
	} else {
		l.Logger.Debug("database query", fields...)
	}
}
