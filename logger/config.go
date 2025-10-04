package logger

const (
	LogLevelDebug = "debug"
	LogLevelInfo  = "info"
	LogLevelWarn  = "warn"
	LogLevelError = "error"
)

var CommonConfigInstance = &CommonConfig{
	LogLevel: LogLevelInfo,
}

type CommonConfig struct {
	LogLevel string `json:"log_level"`
}
