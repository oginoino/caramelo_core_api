package logger

import (
	"context"
	"log/slog"
	"os"
)

// Logger is an alias for slog.Logger to decouple from specific implementation if needed later
type Logger = slog.Logger

// Config holds the configuration for the logger
type Config struct {
	Level  string // "debug", "info", "warn", "error"
	Format string // "json", "text"
}

var (
	defaultLogger *slog.Logger
)

func init() {
	// Initialize with a default JSON logger at INFO level
	defaultLogger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(defaultLogger)
}

// Setup initializes the global logger based on the provided configuration
func Setup(cfg Config) {
	var handler slog.Handler
	opts := &slog.HandlerOptions{
		Level: parseLevel(cfg.Level),
	}

	if cfg.Format == "text" {
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	defaultLogger = slog.New(handler)
	slog.SetDefault(defaultLogger)
}

// Get returns the global logger instance
func Get() *Logger {
	return defaultLogger
}

// Info logs at Info level
func Info(msg string, args ...any) {
	defaultLogger.Info(msg, args...)
}

// Error logs at Error level
func Error(msg string, args ...any) {
	defaultLogger.Error(msg, args...)
}

// Debug logs at Debug level
func Debug(msg string, args ...any) {
	defaultLogger.Debug(msg, args...)
}

// Warn logs at Warn level
func Warn(msg string, args ...any) {
	defaultLogger.Warn(msg, args...)
}

// With creates a child logger with the given attributes
func With(args ...any) *Logger {
	return defaultLogger.With(args...)
}

// FromContext retrieves logger from context (placeholder for future middleware implementation)
// For now, it returns the default logger
func FromContext(ctx context.Context) *Logger {
	return defaultLogger
}

func parseLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
