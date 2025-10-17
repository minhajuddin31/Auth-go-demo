package logger

import (
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var log *zap.Logger

// Init initializes the logger with file rotation
func Init() {
	// Create logs directory if it doesn't exist
	logsDir := "logs"
	if err := os.MkdirAll(logsDir, 0755); err != nil {
		panic("Failed to create logs directory: " + err.Error())
	}

	// Configure file rotation
	fileRotate := &lumberjack.Logger{
		Filename:   filepath.Join(logsDir, "auth-service.log"),
		MaxSize:    100, // megabytes
		MaxBackups: 3,
		MaxAge:     28,   // days
		Compress:   true, // compress rotated files
	}

	// Create a custom encoder config
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// Create core with both console and file output
	core := zapcore.NewTee(
		// Console output
		zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig),
			zapcore.AddSync(os.Stdout),
			zapcore.InfoLevel,
		),
		// File output with rotation
		zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig),
			zapcore.AddSync(fileRotate),
			zapcore.InfoLevel,
		),
	)

	// Create logger with the core
	log = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
}

// Get returns the logger instance
func Get() *zap.Logger {
	if log == nil {
		Init()
	}
	return log
}

// Sync flushes any buffered log entries
func Sync() {
	if log != nil {
		_ = log.Sync()
	}
}

// Fatal logs a message at Fatal level and then calls os.Exit(1)
func Fatal(msg string, fields ...zapcore.Field) {
	Get().Fatal(msg, fields...)
}

// Error logs a message at Error level
func Error(msg string, fields ...zapcore.Field) {
	Get().Error(msg, fields...)
}

// Warn logs a message at Warn level
func Warn(msg string, fields ...zapcore.Field) {
	Get().Warn(msg, fields...)
}

// Info logs a message at Info level
func Info(msg string, fields ...zapcore.Field) {
	Get().Info(msg, fields...)
}

// Debug logs a message at Debug level
func Debug(msg string, fields ...zapcore.Field) {
	Get().Debug(msg, fields...)
}
