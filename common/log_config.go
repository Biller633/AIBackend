package common

import (
	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"log"
	"os"
	"time"
)

// InitLogger 初始化日志，支持每日切割，保留7天
// logName 仅文件名前缀，如 "app"、"admin"、"task"
func InitLogger(logName string) {
	logDir := "logs"
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		_ = os.Mkdir(logDir, 0755)
	}
	writer, err := rotatelogs.New(
		logDir+"/"+logName+".log.%Y-%m-%d",
		rotatelogs.WithMaxAge(7*24*time.Hour),     // 保留7天
		rotatelogs.WithRotationTime(24*time.Hour), // 每天切割
	)
	if err != nil {
		log.Fatalf("无法初始化日志切割: %v", err)
	}
	log.SetOutput(writer)
}
