package logger

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logging 日志配置
type Config struct {
	Namespace  string      `yaml:"namespace" json:"namespace"`   // 命名空间
	Production bool        `yaml:"production" json:"production"` // 是否生产环境
	Level      string      `yaml:"level" json:"level"`           // 全局日志级别
	File       LoggingFile `yaml:"file" json:"file"`             // 日志文件
}

// LoggingFile 日志文件配置
type LoggingFile struct {
	Enable bool   `json:"enable" yaml:"enable"`
	Path   string `json:"path" yaml:"path"`
	// Dir    string `json:"dir" yaml:"dir"`

	// MaxSize is the maximum size in megabytes of the log file before it gets
	// rotated. It defaults to 100 megabytes.
	MaxSize int `json:"maxsize" yaml:"maxsize"`

	// MaxAge is the maximum number of days to retain old log files based on the
	// timestamp encoded in their filename.  Note that a day is defined as 24
	// hours and may not exactly correspond to calendar days due to daylight
	// savings, leap seconds, etc. The default is not to remove old log files
	// based on age.
	MaxAge int `json:"maxage" yaml:"maxage"`

	// MaxBackups is the maximum number of old log files to retain.  The default
	// is to retain all old log files (though MaxAge may still cause them to get
	// deleted.)
	MaxBackups int `json:"maxbackups" yaml:"maxbackups"`

	// LocalTime determines if the time used for formatting the timestamps in
	// backup files is the computer's local time.  The default is to use UTC
	// time.
	LocalTime bool `json:"localtime" yaml:"localtime"`

	// Compress determines if the rotated log files should be compressed
	// using gzip.
	Compress bool `json:"compress" yaml:"compress"`
}

var (
	l      *zap.Logger
	s      *zap.SugaredLogger
	logger *myLogger
)

func timeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(fmt.Sprintf("[%s]", t.Format("2006-01-02 15:04:05")))
}

func InitLogger(logging Config) {
	rand.Seed(time.Now().UnixNano())
	if logging.Production {
		cores := make([]zapcore.Core, 0)
		if logging.File.Enable {
			cores = append(cores, rollingFile(logging))
		}
		//cores = append(cores, console(logging))
		core := zapcore.NewTee(cores...)

		l = zap.New(core)
	} else {
		l = consoleLogger(logging)
	}
	l = l.WithOptions(zap.AddCallerSkip(1), zap.AddCaller(), zap.AddStacktrace(zap.DPanicLevel))
	s = l.Sugar()
	logger = newMyLogger(l, s)
}

func L() *zap.Logger {
	return logger.l
}

func S() *zap.SugaredLogger {
	return logger.s
}

func StdLogger() Logger {
	return logger
}

func SyncLogs() {
	logger.Sync()
}

func consoleLogger(logging Config) *zap.Logger {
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
	customCfg := zap.Config{
		Level:            currLevel,
		Development:      !logging.Production,
		Encoding:         "console",
		EncoderConfig:    encoderCfg,
		OutputPaths:      []string{"stderr"},
		ErrorOutputPaths: []string{"stderr"},
	}
	l, _ := customCfg.Build()
	return l
}

func newMyLogger(l *zap.Logger, sugaredLogger *zap.SugaredLogger) *myLogger {
	l = l.WithOptions()
	return &myLogger{
		l: l,
		s: sugaredLogger,
	}
}

func (ml *myLogger) replaceZapLogger(l *zap.Logger) {
	ml.mu.Lock()
	defer ml.mu.Unlock()
	ml.l.Sync()
	ml.l = l
	ml.s = l.Sugar()
}

func (ml *myLogger) S() *zap.SugaredLogger {
	ml.mu.RLock()
	s := ml.s
	ml.mu.RUnlock()
	return s
}

func (ml *myLogger) L() *zap.Logger {
	ml.mu.RLock()
	l := ml.l
	ml.mu.RUnlock()
	return l
}

func (ml *myLogger) named(s string) Logger {
	ml.mu.RLock()
	defer ml.mu.RLock()
	return newMyLogger(ml.l, ml.s.Named(s))
}

type (
	Logger interface {
		Trace(args ...interface{})
		Debug(args ...interface{})
		Info(args ...interface{})
		Warn(args ...interface{})
		Error(args ...interface{})

		Tracef(format string, args ...interface{})
		Debugf(format string, args ...interface{})
		Infof(format string, args ...interface{})
		Warnf(format string, args ...interface{})
		Errorf(format string, args ...interface{})

		Tracew(msg string, kvs ...interface{})
		Debugw(msg string, kvs ...interface{})
		Infow(msg string, kvs ...interface{})
		Warnw(msg string, kvs ...interface{})
		Errorw(msg string, kvs ...interface{})
	}

	myLogger struct {
		mu sync.RWMutex
		l  *zap.Logger
		s  *zap.SugaredLogger
	}
)

func (ml *myLogger) Trace(args ...interface{}) { ml.S().Debug(args...) }
func (ml *myLogger) Debug(args ...interface{}) { ml.S().Debug(args...) }
func (ml *myLogger) Info(args ...interface{})  { ml.S().Info(args...) }
func (ml *myLogger) Warn(args ...interface{})  { ml.S().Warn(args...) }
func (ml *myLogger) Error(args ...interface{}) { ml.S().Error(args...) }

func (ml *myLogger) Errorf(format string, args ...interface{}) { ml.S().Errorf(format, args...) }
func (ml *myLogger) Debugf(format string, args ...interface{}) { ml.S().Debugf(format, args...) }
func (ml *myLogger) Tracef(format string, args ...interface{}) { ml.S().Debugf(format, args...) }
func (ml *myLogger) Infof(format string, args ...interface{})  { ml.S().Infof(format, args...) }
func (ml *myLogger) Warnf(format string, args ...interface{})  { ml.S().Warnf(format, args...) }

func (ml *myLogger) Tracew(msg string, kvs ...interface{}) { ml.S().Debugw(msg, kvs...) }
func (ml *myLogger) Debugw(msg string, kvs ...interface{}) { ml.S().Debugw(msg, kvs...) }
func (ml *myLogger) Infow(msg string, kvs ...interface{})  { ml.S().Infow(msg, kvs...) }
func (ml *myLogger) Warnw(msg string, kvs ...interface{})  { ml.S().Warnw(msg, kvs...) }
func (ml *myLogger) Errorw(msg string, kvs ...interface{}) { ml.S().Errorw(msg, kvs...) }

func (ml *myLogger) Sync() {
	if ml.l != nil {
		_ = ml.l.Sync()
	}
	if ml.s != nil {
		_ = ml.s.Sync()
	}
}

func Trace(args ...interface{}) { logger.S().Debug(args...) }
func Debug(args ...interface{}) { logger.S().Debug(args...) }
func Info(args ...interface{})  { logger.S().Info(args...) }
func Warn(args ...interface{})  { logger.S().Warn(args...) }
func Error(args ...interface{}) { logger.S().Error(args...) }
func Fatal(args ...interface{}) { logger.S().Fatal(args...) }

func Tracef(format string, args ...interface{}) { logger.S().Debugf(format, args...) }
func Debugf(format string, args ...interface{}) { logger.S().Debugf(format, args...) }
func Infof(format string, args ...interface{})  { logger.S().Infof(format, args...) }
func Warnf(format string, args ...interface{})  { logger.S().Warnf(format, args...) }
func Errorf(format string, args ...interface{}) { logger.S().Errorf(format, args...) }
func Fatalf(format string, args ...interface{}) { logger.S().Fatalf(format, args...) }

func Tracew(msg string, kvs ...interface{}) { logger.S().Debugw(msg, kvs...) }
func Debugw(msg string, kvs ...interface{}) { logger.S().Debugw(msg, kvs...) }
func Infow(msg string, kvs ...interface{})  { logger.S().Infow(msg, kvs...) }
func Warnw(msg string, kvs ...interface{})  { logger.S().Warnw(msg, kvs...) }
func Errorw(msg string, kvs ...interface{}) { logger.S().Errorw(msg, kvs...) }

func CheckFatal(err error) {
	if err != nil {
		Fatal(err)
	}
}
