package logger

import (
	"log"
)

var Default Logger = &DefaultLogger{}

type Logger interface {
	Debug(format string, args ...interface{})
	Info(format string, args ...interface{})
	Warn(format string, args ...interface{})
	Error(format string, args ...interface{})
}

type DefaultLogger struct {
}

func (l *DefaultLogger) Debug(format string, args ...interface{}) {
	if CommonConfigInstance.LogLevel == LogLevelDebug {
		log.Printf(format, args...)
	}
}

func (l *DefaultLogger) Info(format string, args ...interface{}) {
	if CommonConfigInstance.LogLevel == LogLevelInfo {
		log.Printf(format, args...)
	}
}

func (l *DefaultLogger) Warn(format string, args ...interface{}) {
	if CommonConfigInstance.LogLevel == LogLevelWarn {
		log.Printf(format, args...)
	}
}

func (l *DefaultLogger) Error(format string, args ...interface{}) {
	if CommonConfigInstance.LogLevel == LogLevelError {
		log.Printf(format, args...)
	}
}

func Info(format string, args ...interface{}) {
	Default.Info(format, args...)
}

func Debug(format string, args ...interface{}) {
	Default.Debug(format, args...)
}

func Warn(format string, args ...interface{}) {
	Default.Warn(format, args...)
}

func Error(format string, args ...interface{}) {
	Default.Error(format, args...)
}
