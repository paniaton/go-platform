# Logger Package

Package logger provides structured JSON logging built on Go's standard library log/slog.

The logger outputs JSON-formatted logs with support for:

- Multiple log levels (DEBUG, INFO, WARN, ERROR)
- Structured key-value fields
- Context-aware logging with correlation IDs
- Child loggers with persistent context fields
- High performance (>10,000 messages/second)

## Basic Usage

```go
log := logger.New(logger.Config{
    Level:  logger.LevelInfo,
    Output: os.Stdout,
})

log.Info("user logged in", "user_id", "12345", "ip", "192.168.1.1")
```

## Output Format

Logs are output as newline-delimited JSON:

```json
{"time":"2024-01-15T10:30:00Z","level":"INFO","msg":"user logged in","user_id":"12345","ip":"192.168.1.1"}
```

## Log Levels

The logger supports four levels with hierarchical filtering:

- **DEBUG**: Detailed diagnostic information
- **INFO**: General informational messages
- **WARN**: Warning messages for potentially harmful situations
- **ERROR**: Error messages for serious problems

## Contextual Logging

Create child loggers with persistent fields:

```go
requestLog := log.With("request_id", "abc-123", "user", "john")
requestLog.Info("processing request")  // includes request_id and user fields
requestLog.Error("validation failed")  // includes request_id and user fields
```

## Context Support

Extract correlation IDs from [context.Context]:

```go
ctx := context.WithValue(context.Background(), "correlation_id", "xyz-789")
log.InfoContext(ctx, "processing started")
```

## Performance

The logger is designed for high throughput:

- Built on `log/slog` for minimal allocations
- JSON encoding via standard library
- Target: >10,000 messages/second on modern hardware

## Thread Safety

Logger instances are safe for concurrent use by multiple goroutines.
