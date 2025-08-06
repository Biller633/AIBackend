package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func console(logging Config) zapcore.Core {
	encoderCfg := zapcore.EncoderConfig{
		TimeKey:        "T",
		LevelKey:       "L",
		NameKey:        "N",
		CallerKey:      "C",
		MessageKey:     "M",
		StacktraceKey:  "S",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalColorLevelEncoder,
		EncodeTime:     timeEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
	currLevel := zap.NewAtomicLevel()
	currLevel.UnmarshalText([]byte(logging.Level))

	encoder := zapcore.NewConsoleEncoder(encoderCfg)
	enablerFunc := zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
		return lvl >= currLevel.Level()
	})

	writeSyncer := zapcore.Lock(os.Stderr)

	return zapcore.NewCore(encoder, writeSyncer, enablerFunc)
}

func Console(encoderCfg zapcore.EncoderConfig, level string) zapcore.Core {
	currLevel := zap.NewAtomicLevel()
	currLevel.UnmarshalText([]byte(level))

	encoder := zapcore.NewConsoleEncoder(encoderCfg)
	enablerFunc := zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
		return lvl >= currLevel.Level()
	})

	writeSyncer := zapcore.Lock(os.Stderr)

	return zapcore.NewCore(encoder, writeSyncer, enablerFunc)
}
