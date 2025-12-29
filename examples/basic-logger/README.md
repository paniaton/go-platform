# Logger Examples

This directory contains practical examples demonstrating the logger package features.

## Running the Examples

```bash
cd examples/basic-logger
go run main.go
```

## What's Demonstrated

### Example 1: Log Levels
- DEBUG, INFO, WARN, ERROR levels
- Level filtering (DEBUG messages are filtered out with INFO level)

### Example 2: Structured Fields
- String, numeric, and boolean fields
- Mixed type logging
- Complex data structures

### Example 3: Child Loggers
- Creating child loggers with persistent context using `With()`
- Request-scoped logging
- Job-scoped logging

### Example 4: Contextual Logging
- Extracting correlation IDs from `context.Context`
- Distributed tracing support
- Request ID propagation

### Example 5: Error Logging
- Logging errors with rich context
- Error types and error messages
- Contextual error logging

## Expected Output

The examples produce JSON logs to stdout. Each log entry is a single line of JSON:

```json
{"time":"2024-01-15T10:30:00Z","level":"INFO","msg":"Application started successfully"}
{"time":"2024-01-15T10:30:00Z","level":"INFO","msg":"user logged in","user_id":"usr_12345","email":"john@example.com","method":"oauth"}
{"time":"2024-01-15T10:30:00Z","level":"INFO","msg":"request received","request_id":"req-789","user_id":"usr-456","endpoint":"/api/orders"}
```

## Key Takeaways

1. **Use structured fields** instead of string interpolation
2. **Create child loggers** for request/session context
3. **Use appropriate log levels** for filtering
4. **Include rich context** in error logs
5. **Leverage context.Context** for distributed tracing

## Related Documentation

- [Logger Package Guide](../../docs/logger.md)
- [API Reference](../../pkg/logger/)

## Modifying the Examples

Feel free to modify `main.go` to experiment with different logging scenarios:

- Change log level to `LevelDebug` to see debug messages
- Add more structured fields
- Create custom error types
- Experiment with different context values
