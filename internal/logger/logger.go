package logger

import (
	"io"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Logger 日志结构体
type Logger struct {
	*logrus.Logger
}

// Config 日志配置
type Config struct {
	Level      string
	Format     string
	Output     string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   bool
}

// NewLogger 创建新的日志实例
func NewLogger(config Config) *Logger {
	log := logrus.New()

	// 设置日志级别
	level, err := logrus.ParseLevel(config.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	log.SetLevel(level)

	// 设置日志格式
	switch config.Format {
	case "json":
		log.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
	default:
		log.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
		})
	}

	// 设置输出
	switch config.Output {
	case "file":
		// 确保日志目录存在
		logDir := filepath.Dir("logs/app.log")
		if err := os.MkdirAll(logDir, 0755); err != nil {
			log.SetOutput(os.Stdout)
			log.Warn("Failed to create log directory, using stdout")
		} else {
			log.SetOutput(&lumberjack.Logger{
				Filename:   "logs/app.log",
				MaxSize:    config.MaxSize,
				MaxBackups: config.MaxBackups,
				MaxAge:     config.MaxAge,
				Compress:   config.Compress,
			})
		}
	default:
		log.SetOutput(os.Stdout)
	}

	return &Logger{Logger: log}
}

// WithRequestID 添加请求ID到日志
func (l *Logger) WithRequestID(requestID string) *logrus.Entry {
	return l.WithField("request_id", requestID)
}

// WithUserID 添加用户ID到日志
func (l *Logger) WithUserID(userID string) *logrus.Entry {
	return l.WithField("user_id", userID)
}

// WithFields 添加多个字段到日志
func (l *Logger) WithFields(fields logrus.Fields) *logrus.Entry {
	return l.Logger.WithFields(fields)
}

// GinMiddleware 返回Gin中间件
func (l *Logger) GinMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		l.WithFields(logrus.Fields{
			"status_code": param.StatusCode,
			"latency":     param.Latency,
			"client_ip":   param.ClientIP,
			"method":      param.Method,
			"path":        param.Path,
			"user_agent":  param.Request.UserAgent(),
			"error":       param.ErrorMessage,
		}).Info("HTTP Request")
		return ""
	})
}

// LogPanic 记录panic错误
func (l *Logger) LogPanic(recovered interface{}) {
	l.WithField("panic", recovered).Error("Application panic")
}

// LogError 记录错误
func (l *Logger) LogError(err error, msg string) {
	if err != nil {
		l.WithError(err).Error(msg)
	} else {
		l.Error(msg)
	}
}

// LogInfo 记录信息
func (l *Logger) LogInfo(msg string, fields ...logrus.Fields) {
	if len(fields) > 0 {
		l.WithFields(fields[0]).Info(msg)
	} else {
		l.Info(msg)
	}
}

// LogWarn 记录警告
func (l *Logger) LogWarn(msg string, fields ...logrus.Fields) {
	if len(fields) > 0 {
		l.WithFields(fields[0]).Warn(msg)
	} else {
		l.Warn(msg)
	}
}

// LogDebug 记录调试信息
func (l *Logger) LogDebug(msg string, fields ...logrus.Fields) {
	if len(fields) > 0 {
		l.WithFields(fields[0]).Debug(msg)
	} else {
		l.Debug(msg)
	}
}

// GetWriter 获取日志写入器
func (l *Logger) GetWriter() io.Writer {
	return l.Writer()
}

// SetLevel 设置日志级别
func (l *Logger) SetLevel(level string) {
	if logLevel, err := logrus.ParseLevel(level); err == nil {
		l.Logger.SetLevel(logLevel)
	}
}
