package logger

import (
	"context"
	"errors"
	gormlogger "gorm.io/gorm/logger"
	"time"
)

// GormLoggerAdapter GORM日志适配器
type GormLoggerAdapter struct {
	logger Logger
}

// NewGormLoggerAdapter 创建GORM日志适配器
func NewGormLoggerAdapter() gormlogger.Interface {
	return &GormLoggerAdapter{logger: GetLogger()}
}

// LogMode 设置日志级别
func (l *GormLoggerAdapter) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	return l
}

// Info 记录信息日志
func (l *GormLoggerAdapter) Info(ctx context.Context, msg string, data ...interface{}) {
	l.logger.Infof(msg, data...)
}

// Warn 记录警告日志
func (l *GormLoggerAdapter) Warn(ctx context.Context, msg string, data ...interface{}) {
	l.logger.Warnf(msg, data...)
}

// Error 记录错误日志
func (l *GormLoggerAdapter) Error(ctx context.Context, msg string, data ...interface{}) {
	l.logger.Errorf(msg, data...)
}

// Trace 记录SQL追踪日志
func (l *GormLoggerAdapter) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()

	fields := []Field{
		String("sql", sql),
		Int64("rows", rows),
		Duration("elapsed", elapsed),
	}

	if err != nil && !errors.Is(err, gormlogger.ErrRecordNotFound) {
		l.logger.Error("database query error", append(fields, Err(err))...)
	} else if elapsed > 200*time.Millisecond {
		l.logger.Warn("slow query", fields...)
	} else {
		l.logger.Debug("database query", fields...)
	}
}
