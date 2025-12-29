# API Contracts: Core Library Packages

**Date**: 2025-12-24
**Purpose**: Define the public API contracts for all five library packages

---

## 1. Config Package API Contract

### Public API

```go
package config

// Load loads and validates configuration from file and environment
func Load[T any](filename string, opts ...Option) (T, error)

// Option configures the loader
type Option func(*Loader[T])

// WithValidator adds custom validation
func WithValidator[T any](fn func(T) error) Option[T]

// WithDefaults provides default values
func WithDefaults[T any](defaults T) Option[T]

// ValidationError represents configuration errors
type ValidationError struct {
    Field   string
    Value   interface{}
    Message string
}

func (e *ValidationError) Error() string
```

### Usage Example

```go
type AppConfig struct {
    Port    int           `yaml:"port" env:"PORT" default:"8080"`
    Timeout time.Duration `yaml:"timeout" env:"TIMEOUT" default:"30s"`
    Debug   bool          `yaml:"debug" env:"DEBUG" default:"false"`
}

// Load configuration
cfg, err := config.Load[AppConfig]("config.yaml")
if err != nil {
    log.Fatal(err)
}

// Access configuration
fmt.Println("Server port:", cfg.Port)
```

### Contract Guarantees

1. **Precedence**: Environment variables > YAML file > struct defaults
2. **Type Safety**: Returns strongly-typed struct, not map[string]interface{}
3. **Validation**: Returns error if required fields missing or invalid
4. **Thread Safety**: Returned config is immutable
5. **Error Clarity**: ValidationError includes field name and reason

---

## 2. Logger Package API Contract

### Public API

```go
package logger

// New creates a new logger with configuration
func New(cfg Config) *Logger

// Config configures logger behavior
type Config struct {
    Level      Level
    Output     io.Writer
    AddSource  bool
}

// Level represents log severity
type Level int

const (
    LevelDebug Level = iota
    LevelInfo
    LevelWarn
    LevelError
)

// Logger provides structured logging
type Logger struct {}

// Debug logs debug message with structured fields
func (l *Logger) Debug(msg string, keysAndValues ...interface{})

// Info logs info message
func (l *Logger) Info(msg string, keysAndValues ...interface{})

// Warn logs warning message
func (l *Logger) Warn(msg string, keysAndValues ...interface{})

// Error logs error message
func (l *Logger) Error(msg string, keysAndValues ...interface{})

// With returns a new logger with additional context fields
func (l *Logger) With(keysAndValues ...interface{}) *Logger

// WithContext returns a logger that extracts correlation ID from context
func (l *Logger) WithContext(ctx context.Context) *Logger

// WithCorrelationID adds correlation ID to context
func WithCorrelationID(ctx context.Context, id string) context.Context
```

### Usage Example

```go
// Create logger
logger := logger.New(logger.Config{
    Level:  logger.LevelInfo,
    Output: os.Stdout,
})

// Log with structured fields
logger.Info("server started",
    "port", 8080,
    "env", "production",
)

// Create logger with context
reqLogger := logger.With("component", "http-server")
reqLogger.Info("handling request", "path", "/api/users")

// Use context for correlation IDs
ctx := logger.WithCorrelationID(context.Background(), "req-123")
logger.WithContext(ctx).Info("processing request")
```

### JSON Output Format

```json
{
  "time": "2025-12-24T10:30:00Z",
  "level": "INFO",
  "msg": "server started",
  "port": 8080,
  "env": "production"
}
```

### Contract Guarantees

1. **Structured Output**: All logs in JSON format
2. **Level Filtering**: Only logs at or above configured level are output
3. **Thread Safety**: Safe for concurrent use
4. **Performance**: High throughput (10,000+ msgs/sec target)
5. **Context Aware**: Correlation IDs from context automatically included

---

## 3. Errors Package API Contract

### Public API

```go
package errors

// Wrap wraps an error with context message and optional metadata
func Wrap(err error, msg string, opts ...Option) error

// New creates a new error with message
func New(msg string, opts ...Option) error

// Join combines multiple errors into one
func Join(errs ...error) error

// Option configures error creation
type Option func(*wrappedError)

// WithField adds structured metadata
func WithField(key string, value interface{}) Option

// WithFields adds multiple fields
func WithFields(fields map[string]interface{}) Option

// As finds the first error in err's chain that matches target
// (re-export from stdlib for convenience)
func As(err error, target interface{}) bool

// Is reports whether any error in err's chain matches target
// (re-export from stdlib for convenience)
func Is(err error, target error) bool

// Common error types for classification
var (
    ErrNotFound      = New("not found")
    ErrUnauthorized  = New("unauthorized")
    ErrInvalidInput  = New("invalid input")
    ErrInternal      = New("internal error")
)
```

### Usage Example

```go
// Wrap error with context
err := database.Query(...)
if err != nil {
    return errors.Wrap(err, "failed to fetch user",
        errors.WithField("user_id", userID),
        errors.WithField("operation", "fetch"),
    )
}

// Create new error with metadata
if user.Age < 18 {
    return errors.New("user too young",
        errors.WithField("age", user.Age),
        errors.WithField("min_age", 18),
    )
}

// Combine multiple errors
errs := errors.Join(err1, err2, err3)

// Type checking
if errors.Is(err, errors.ErrNotFound) {
    // Handle not found case
}
```

### Contract Guarantees

1. **Wrapping**: Preserves original error chain (works with errors.Is/As)
2. **Metadata**: Structured fields attached to errors
3. **Performance**: <1μs overhead per wrap operation
4. **Type Safety**: Compatible with standard library errors package
5. **Stack Traces**: Optional stack capture for debugging

---

## 4. HTTP Utils Package API Contract

### Public API

```go
package httputils

// ProblemDetail represents RFC 7807 error response
type ProblemDetail struct {
    Type     string                 `json:"type"`
    Title    string                 `json:"title"`
    Status   int                    `json:"status"`
    Detail   string                 `json:"detail,omitempty"`
    Instance string                 `json:"instance,omitempty"`
}

// NewProblem creates a new RFC 7807 problem detail
func NewProblem(status int, title, problemType string) *ProblemDetail

// WithDetail adds detailed explanation
func (p *ProblemDetail) WithDetail(detail string) *ProblemDetail

// WithInstance adds request URI
func (p *ProblemDetail) WithInstance(instance string) *ProblemDetail

// WriteProblem writes RFC 7807 response
func WriteProblem(w http.ResponseWriter, problem *ProblemDetail)

// WriteJSON writes JSON response
func WriteJSON(w http.ResponseWriter, status int, data interface{}) error

// ParseJSON parses JSON request body
func ParseJSON[T any](r *http.Request, maxBytes int64) (T, error)

// Middleware wraps http.Handler
type Middleware func(http.Handler) http.Handler

// Chain composes middleware
func Chain(h http.Handler, middleware ...Middleware) http.Handler

// Logging middleware logs requests
func Logging(logger *logger.Logger) Middleware

// Recovery middleware recovers from panics
func Recovery(logger *logger.Logger) Middleware

// Timeout middleware enforces request timeout
func Timeout(timeout time.Duration) Middleware
```

### Usage Example

```go
// Parse JSON request
var req UserRequest
user, err := httputils.ParseJSON[UserRequest](r, 1024*1024) // 1MB limit
if err != nil {
    problem := httputils.NewProblem(
        http.StatusBadRequest,
        "Invalid Request",
        "validation-error",
    ).WithDetail("Invalid JSON payload")
    httputils.WriteProblem(w, problem)
    return
}

// Write JSON response
httputils.WriteJSON(w, http.StatusOK, user)

// Compose middleware
handler := httputils.Chain(myHandler,
    httputils.Logging(logger),
    httputils.Recovery(logger),
    httputils.Timeout(30*time.Second),
)
```

### RFC 7807 Response Format

```json
{
  "type": "https://example.com/errors/validation-error",
  "title": "Validation Error",
  "status": 400,
  "detail": "Field 'email' must be valid email address",
  "instance": "/api/users"
}
```

### Contract Guarantees

1. **RFC 7807 Compliance**: Error responses follow standard format
2. **Content Type**: application/problem+json for errors
3. **Middleware Composition**: Predictable execution order (reverse of chain)
4. **Request Limits**: Enforced max body size prevents DoS
5. **Type Safety**: Generic ParseJSON for compile-time safety

---

## 5. Server Package API Contract

### Public API

```go
package server

// New creates a new HTTP server
func New(cfg Config, logger *logger.Logger) *Server

// Config configures the server
type Config struct {
    Port         int
    ReadTimeout  time.Duration
    WriteTimeout time.Duration
    IdleTimeout  time.Duration
    TLS          *TLSConfig  // Optional
}

// TLSConfig configures TLS
type TLSConfig struct {
    CertFile   string
    KeyFile    string
    MinVersion uint16
}

// Server manages HTTP server lifecycle
type Server struct {}

// Handle registers a handler for a path
func (s *Server) Handle(pattern string, handler http.Handler)

// HandleFunc registers a handler function for a path
func (s *Server) HandleFunc(pattern string, handler http.HandlerFunc)

// Use adds middleware to all routes
func (s *Server) Use(middleware ...httputils.Middleware)

// EnableHealthCheck enables health check endpoint
func (s *Server) EnableHealthCheck(path string)

// AddHealthCheck registers a health check function
func (s *Server) AddHealthCheck(name string, check HealthCheckFunc)

// EnableMetrics enables Prometheus metrics endpoint
func (s *Server) EnableMetrics(path string)

// Start starts the HTTP server (blocking)
func (s *Server) Start() error

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error

// WaitForShutdown waits for shutdown signal
func (s *Server) WaitForShutdown() <-chan struct{}

// HealthCheckFunc performs a health check
type HealthCheckFunc func(context.Context) error
```

### Usage Example

```go
// Create server
srv := server.New(server.Config{
    Port:         8080,
    ReadTimeout:  30 * time.Second,
    WriteTimeout: 30 * time.Second,
}, logger)

// Register routes
srv.HandleFunc("/api/users", usersHandler)
srv.HandleFunc("/api/products", productsHandler)

// Add middleware
srv.Use(
    httputils.Logging(logger),
    httputils.Recovery(logger),
)

// Enable health and metrics
srv.EnableHealthCheck("/health")
srv.AddHealthCheck("database", func(ctx context.Context) error {
    return db.Ping(ctx)
})
srv.EnableMetrics("/metrics")

// Start server with graceful shutdown
go func() {
    if err := srv.Start(); err != nil {
        logger.Error("server failed", "error", err)
    }
}()

// Wait for shutdown signal
<-srv.WaitForShutdown()
logger.Info("server stopped")
```

### Health Check Response

```json
{
  "status": "healthy",
  "timestamp": "2025-12-24T10:30:00Z",
  "checks": {
    "database": {
      "status": "pass"
    }
  }
}
```

### Metrics Response (Prometheus Text Format)

```
# HELP http_requests_total Total HTTP requests
# TYPE http_requests_total counter
http_requests_total{method="GET",status="200"} 1234

# HELP http_request_duration_seconds Request latency
# TYPE http_request_duration_seconds histogram
http_request_duration_seconds_bucket{le="0.01"} 100
http_request_duration_seconds_sum 123.45
http_request_duration_seconds_count 1234
```

### Contract Guarantees

1. **Graceful Shutdown**: Completes in-flight requests before stopping
2. **Signal Handling**: SIGTERM and SIGINT trigger graceful shutdown
3. **TLS Support**: Optional TLS with configurable parameters
4. **Panic Recovery**: Recovers from handler panics without crashing
5. **Metrics**: Prometheus-compatible metrics endpoint
6. **Health Checks**: Extensible health check system with per-dependency status

---

## Cross-Package Integration Example

```go
package main

import (
    "context"
    "github.com/yourorg/go-platform/pkg/config"
    "github.com/yourorg/go-platform/pkg/logger"
    "github.com/yourorg/go-platform/pkg/errors"
    "github.com/yourorg/go-platform/pkg/httputils"
    "github.com/yourorg/go-platform/pkg/server"
)

type AppConfig struct {
    Server  server.Config  `yaml:"server"`
    Logging logger.Config  `yaml:"logging"`
}

func main() {
    // Load configuration
    cfg, err := config.Load[AppConfig]("config.yaml")
    if err != nil {
        panic(err)
    }

    // Create logger
    log := logger.New(cfg.Logging)

    // Create server
    srv := server.New(cfg.Server, log)

    // Register handler
    srv.HandleFunc("/api/hello", func(w http.ResponseWriter, r *http.Request) {
        ctx := logger.WithCorrelationID(r.Context(), generateID())

        log.WithContext(ctx).Info("handling request", "path", r.URL.Path)

        // Simulate error
        err := doSomething()
        if err != nil {
            wrapped := errors.Wrap(err, "operation failed",
                errors.WithField("path", r.URL.Path),
            )

            problem := httputils.NewProblem(
                http.StatusInternalServerError,
                "Internal Server Error",
                "internal-error",
            ).WithDetail(wrapped.Error())

            httputils.WriteProblem(w, problem)
            return
        }

        httputils.WriteJSON(w, http.StatusOK, map[string]string{
            "message": "Hello, World!",
        })
    })

    // Enable observability
    srv.EnableHealthCheck("/health")
    srv.EnableMetrics("/metrics")

    // Start with graceful shutdown
    go srv.Start()
    <-srv.WaitForShutdown()
}
```

---

## API Stability Guarantee

All packages follow semantic versioning:
- **MAJOR**: Breaking API changes
- **MINOR**: Backward-compatible additions
- **PATCH**: Bug fixes

Public API (exported functions/types) will maintain backward compatibility within major versions.
