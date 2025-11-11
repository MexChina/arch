package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	globalLogger *log.Logger
	logLevel     int
	once         sync.Once
)

// 日志级别常量
const (
	LevelDebug = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelFatal
	LevelPanic
)

type Config struct {
	Mode       string `yaml:"mode"`        // 运行模式: dev, test, pro
	Level      string `yaml:"level"`       // 日志级别: debug, info, warn, error
	Path       string `yaml:"path"`        // 日志文件路径
	MaxSize    int    `yaml:"max_size"`    // 单个文件最大大小(MB)
	MaxBackups int    `yaml:"max_backups"` // 最大备份文件数
	MaxAge     int    `yaml:"max_age"`     // 最大保存天数
	Compress   bool   `yaml:"compress"`    // 是否压缩
}

// InitLogger 初始化全局日志器
func InitLogger(config *Config) error {
	var err error
	once.Do(func() {
		globalLogger, logLevel, err = createLogger(config)
	})
	return err
}

// createLogger 创建日志器
func createLogger(config *Config) (*log.Logger, int, error) {
	var writers []io.Writer

	// 设置日志级别
	level := getLogLevel(config.Level)

	// 根据模式配置输出目标
	switch config.Mode {
	case "dev", "test":
		// 开发/测试模式：控制台输出
		writers = append(writers, os.Stdout)
	case "pro":
		// 生产模式：文件输出
		if config.Path == "" {
			return nil, level, fmt.Errorf("生产模式必须配置日志文件路径")
		}
		fileWriter, err := createFileWriter(config)
		if err != nil {
			return nil, level, err
		}
		writers = append(writers, fileWriter)

	default:
		// 默认模式：控制台输出
		writers = append(writers, os.Stdout)
	}

	// 创建多输出写入器
	multiWriter := io.MultiWriter(writers...)

	// 创建 logger
	logger := log.New(multiWriter, "", 0)

	// 记录初始化日志
	logger.Printf("日志系统初始化完成 - 模式: %s, 级别: %s", config.Mode, config.Level)

	return logger, level, nil
}

// createFileWriter 创建文件输出器
func createFileWriter(config *Config) (io.Writer, error) {
	// 确保日志目录存在
	if err := os.MkdirAll(filepath.Dir(config.Path), 0755); err != nil {
		return nil, fmt.Errorf("创建日志目录失败: %w", err)
	}

	return &lumberjack.Logger{
		Filename:   config.Path,
		MaxSize:    config.MaxSize,
		MaxBackups: config.MaxBackups,
		MaxAge:     config.MaxAge,
		Compress:   config.Compress,
	}, nil
}

// getLogLevel 获取日志级别
func getLogLevel(level string) int {
	switch strings.ToLower(level) {
	case "debug":
		return LevelDebug
	case "info":
		return LevelInfo
	case "warn", "warning":
		return LevelWarn
	case "error":
		return LevelError
	case "fatal":
		return LevelFatal
	case "panic":
		return LevelPanic
	default:
		return LevelInfo
	}
}

// GetLogger 获取全局日志器
func GetLogger() *log.Logger {
	if globalLogger == nil {
		// 如果没有初始化，返回一个默认的控制台日志器
		return log.New(os.Stdout, "", 0)
	}
	return globalLogger
}

// Sync 刷新日志缓冲区 (lumberjack 会自动处理，这里为了兼容性保留)
func Sync() error {
	return nil
}

// shouldLog 判断是否应该记录该级别的日志
func shouldLog(level int) bool {
	return level >= logLevel
}

// logInternal 内部日志记录方法
func logInternal(level string, format string, args ...any) {
	if !shouldLog(getLogLevel(level)) {
		return
	}

	logger := GetLogger()
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")

	// 获取调用者信息
	_, file, line, ok := runtime.Caller(2)
	if !ok {
		file = "unknown"
		line = 0
	} else {
		// 只保留文件名
		if idx := strings.LastIndex(file, "/"); idx != -1 {
			file = file[idx+1:]
		}
	}

	// 构建日志前缀
	prefix := fmt.Sprintf("%s %s %s:%d ", timestamp, strings.ToUpper(level), file, line)

	if len(args) == 0 {
		logger.Print(prefix + format)
	} else {
		logger.Printf(prefix+format, args...)
	}
}

// 基础日志方法
func Request(msg string) {
	logger := GetLogger()
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	logger.Printf("[%s] [REQ] %s", timestamp, msg)
}

func Debug(msg string) {
	logInternal("debug", msg)
}

func Info(msg string) {
	logInternal("info", msg)
}

func Warn(msg string) {
	logInternal("warn", msg)
}

func Error(msg string) {
	logInternal("error", msg)
}

func Fatal(msg string) {
	logInternal("fatal", msg)
	os.Exit(1)
}

func Panic(msg string) {
	logInternal("panic", msg)
	panic(msg)
}

// 格式化日志方法

func Debugf(format string, args ...any) {
	logInternal("debug", format, args...)
}

func Infof(format string, args ...any) {
	logInternal("info", format, args...)
}

func Warnf(format string, args ...any) {
	logInternal("warn", format, args...)
}

func Errorf(format string, args ...any) {
	logInternal("error", format, args...)
}

func Fatalf(format string, args ...any) {
	logInternal("fatal", format, args...)
	os.Exit(1)
}

func Panicf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	logInternal("panic", msg)
	panic(msg)
}

// 带字段的日志方法 (简化版，使用键值对格式)

func Debugw(msg string, keysAndValues ...any) {
	logWithFields("debug", msg, keysAndValues...)
}

func Infow(msg string, keysAndValues ...any) {
	logWithFields("info", msg, keysAndValues...)
}

func Warnw(msg string, keysAndValues ...any) {
	logWithFields("warn", msg, keysAndValues...)
}

func Errorw(msg string, keysAndValues ...any) {
	logWithFields("error", msg, keysAndValues...)
}

func Fatalw(msg string, keysAndValues ...any) {
	logWithFields("fatal", msg, keysAndValues...)
	os.Exit(1)
}

func Panicw(msg string, keysAndValues ...any) {
	logWithFields("panic", msg, keysAndValues...)
	panic(msg)
}

// logWithFields 带字段的日志记录
func logWithFields(level, msg string, keysAndValues ...any) {
	if !shouldLog(getLogLevel(level)) {
		return
	}

	logger := GetLogger()
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")

	// 获取调用者信息
	_, file, line, ok := runtime.Caller(3)
	if !ok {
		file = "unknown"
		line = 0
	} else {
		if idx := strings.LastIndex(file, "/"); idx != -1 {
			file = file[idx+1:]
		}
	}

	// 构建字段字符串
	var fields strings.Builder
	for i := 0; i < len(keysAndValues); i += 2 {
		if i+1 < len(keysAndValues) {
			key := fmt.Sprintf("%v", keysAndValues[i])
			value := keysAndValues[i+1]
			if i > 0 {
				fields.WriteString(" ")
			}
			fields.WriteString(fmt.Sprintf("%s=%v", key, value))
		}
	}

	prefix := fmt.Sprintf("[%s] [%s] %s:%d ", timestamp, strings.ToUpper(level), file, line)

	if fields.Len() > 0 {
		logger.Printf("%s%s %s", prefix, msg, fields.String())
	} else {
		logger.Printf("%s%s", prefix, msg)
	}
}

// 常用字段快捷方法

// WithField 创建带字段的日志消息
func WithField(key string, value any) *log.Logger {
	return WithFields(map[string]any{key: value})
}

// WithFields 创建带多个字段的日志消息
func WithFields(fields map[string]any) *log.Logger {
	logger := GetLogger()

	// 创建一个新的 logger，重写 Output 方法
	return log.New(logger.Writer(), buildPrefix(fields), logger.Flags())
}

// WithError 创建带错误字段的日志消息
func WithError(err error) *log.Logger {
	return WithField("error", err.Error())
}

// WithRequestID 创建带请求ID字段的日志消息
func WithRequestID(requestID string) *log.Logger {
	return WithField("request_id", requestID)
}

// buildPrefix 构建日志前缀
func buildPrefix(fields map[string]any) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")

	// 获取调用者信息
	_, file, line, ok := runtime.Caller(2)
	if !ok {
		file = "unknown"
		line = 0
	} else {
		if idx := strings.LastIndex(file, "/"); idx != -1 {
			file = file[idx+1:]
		}
	}

	var fieldStrs []string
	for key, value := range fields {
		fieldStrs = append(fieldStrs, fmt.Sprintf("%s=%v", key, value))
	}

	fieldsStr := ""
	if len(fieldStrs) > 0 {
		fieldsStr = " " + strings.Join(fieldStrs, " ")
	}

	return fmt.Sprintf("[%s] %s:%d%s ", timestamp, file, line, fieldsStr)
}

// GetCallerInfo 获取调用者信息
func GetCallerInfo(skip int) (function, file string, line int) {
	pc, file, line, ok := runtime.Caller(skip + 1)
	if !ok {
		return "unknown", "unknown", 0
	}

	fn := runtime.FuncForPC(pc)
	if fn != nil {
		function = fn.Name()
		// 只保留函数名，去掉包路径
		if idx := strings.LastIndex(function, "/"); idx != -1 {
			function = function[idx+1:]
		}
	}

	// 只保留文件名，去掉路径
	if idx := strings.LastIndex(file, "/"); idx != -1 {
		file = file[idx+1:]
	}

	return function, file, line
}

// 直接使用标准 logger 的方法

func Print(v ...any) {
	GetLogger().Print(v...)
}

func Printf(format string, v ...any) {
	GetLogger().Printf(format, v...)
}

func Println(v ...any) {
	GetLogger().Println(v...)
}
