package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
)

// Config holds logger configuration
type Config struct {
	Level  Level
	Output io.Writer
}

// Logger provides structured logging
type Logger struct {
	config Config
	slog   *slog.Logger
}

// New creates a new logger instance with the provided configuration.
// If Output is nil, it defaults to os.Stdout.
func New(config Config) *Logger {
	if config.Output == nil {
		config.Output = os.Stdout
	}

	// Create JSON handler with configured level
	opts := &slog.HandlerOptions{
		Level: config.Level.toSlogLevel(),
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// Customize level attribute to use our format
			if a.Key == slog.LevelKey {
				level := a.Value.Any().(slog.Level)
				var levelStr string
				switch level {
				case slog.LevelDebug:
					levelStr = "DEBUG"
				case slog.LevelInfo:
					levelStr = "INFO"
				case slog.LevelWarn:
					levelStr = "WARN"
				case slog.LevelError:
					levelStr = "ERROR"
				default:
					levelStr = level.String()
				}
				return slog.String(slog.LevelKey, levelStr)
			}
			return a
		},
	}

	handler := slog.NewJSONHandler(config.Output, opts)
	slogger := slog.New(handler)

	return &Logger{
		config: config,
		slog:   slogger,
	}
}

// Debug logs a debug message with optional structured fields
func (l *Logger) Debug(msg string, keysAndValues ...interface{}) {
	l.slog.Debug(msg, keysAndValues...)
}

// Info logs an info message with optional structured fields
func (l *Logger) Info(msg string, keysAndValues ...interface{}) {
	l.slog.Info(msg, keysAndValues...)
}

// Warn logs a warning message with optional structured fields
func (l *Logger) Warn(msg string, keysAndValues ...interface{}) {
	l.slog.Warn(msg, keysAndValues...)
}

// Error logs an error message with optional structured fields
func (l *Logger) Error(msg string, keysAndValues ...interface{}) {
	l.slog.Error(msg, keysAndValues...)
}

// InfoContext logs an info message with context
func (l *Logger) InfoContext(ctx context.Context, msg string, keysAndValues ...interface{}) {
	args := l.extractContextFields(ctx, keysAndValues)
	l.slog.InfoContext(ctx, msg, args...)
}

// ErrorContext logs an error message with context
func (l *Logger) ErrorContext(ctx context.Context, msg string, keysAndValues ...interface{}) {
	args := l.extractContextFields(ctx, keysAndValues)
	l.slog.ErrorContext(ctx, msg, args...)
}

// With creates a new logger with additional context fields that will be included in all log entries
func (l *Logger) With(keysAndValues ...interface{}) *Logger {
	return &Logger{
		config: l.config,
		slog:   l.slog.With(keysAndValues...),
	}
}

// extractContextFields extracts correlation_id and request_id from context and prepends them to keysAndValues
func (l *Logger) extractContextFields(ctx context.Context, keysAndValues []interface{}) []interface{} {
	args := make([]interface{}, 0, len(keysAndValues)+4)

	// Extract correlation_id if present
	if correlationID := ctx.Value("correlation_id"); correlationID != nil {
		args = append(args, "correlation_id", correlationID)
	}

	// Extract request_id if present
	if requestID := ctx.Value("request_id"); requestID != nil {
		args = append(args, "request_id", requestID)
	}

	// Append original keysAndValues
	args = append(args, keysAndValues...)

	return args
}
