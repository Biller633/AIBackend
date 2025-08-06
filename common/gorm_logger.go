package common

import (
	"context"
	"gorm.io/gorm/logger"
	"log"
	"time"
)

// GormLogger 实现 gorm/logger.Interface，将所有 SQL 日志写入当前全局 log
// 各模块通过 InitLogger("app")、InitLogger("admin") 保证日志独立
// 日志切割、保留由 log_config.go 控制

type GormLogger struct{}

func (l *GormLogger) LogMode(level logger.LogLevel) logger.Interface { return l }
func (l *GormLogger) Info(ctx context.Context, s string, args ...interface{}) {
	log.Printf("[INFO] "+s, args...)
}
func (l *GormLogger) Warn(ctx context.Context, s string, args ...interface{}) {
	log.Printf("[WARN] "+s, args...)
}
func (l *GormLogger) Error(ctx context.Context, s string, args ...interface{}) {
	log.Printf("[ERROR] "+s, args...)
}
func (l *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	sql, rows := fc()
	elapsed := time.Since(begin)
	if err != nil {
		log.Printf("[SQL][ERROR] %s | rows: %d | err: %v | elapsed: %v", sql, rows, err, elapsed)
	} else {
		log.Printf("[SQL] %s | rows: %d | elapsed: %v", sql, rows, elapsed)
	}
}
