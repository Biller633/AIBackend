package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
	"time"
)

func rollingFile(logging Config) zapcore.Core {
	var level zapcore.Level
	if e := level.UnmarshalText([]byte(logging.Level)); e != nil {
		level.Set("DEBUG")
	}

	file := logging.File
	now := time.Now()
	filename := now.Format("2006-01-02_15-04-05") + ".log"
	path := file.Path + "/" + filename
	h := lumberjack.Logger{
		Filename:   path,
		MaxSize:    file.MaxSize,
		MaxBackups: file.MaxBackups,
		MaxAge:     file.MaxAge,
		Compress:   file.Compress,
		LocalTime:  file.LocalTime,
	}
	fileWriter := zapcore.AddSync(&h)
	enablerFunc := zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
		return level.Enabled(lvl)
	})

	config := zapcore.EncoderConfig{
		TimeKey:        "T",
		LevelKey:       "L",
		NameKey:        "N",
		CallerKey:      "C",
		MessageKey:     "M",
		StacktraceKey:  "S",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     timeEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
	encoder := zapcore.NewConsoleEncoder(config)
	return zapcore.NewCore(encoder, fileWriter, enablerFunc)
}
