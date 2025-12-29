# Data Model: Core Library Packages

**Date**: 2025-12-24
**Feature**: Core Library Packages
**Purpose**: Define the core data structures, types, and interfaces for each package

---

## 1. Config Package Data Model

### Core Types

#### Config Loader
```go
// Loader loads configuration from multiple sources with precedence
type Loader[T any] struct {
    sources   []Source        // Configuration sources in precedence order
    validator ValidatorFunc   // Optional validation function
}

// Source represents a configuration source (file, env, defaults)
type Source interface {
    Load() (map[string]interface{}, error)
    Priority() int  // Higher priority overrides lower
}
```

#### Configuration Structure (User-Defined)
```go
// Example user configuration (consumers define their own)
type Config struct {
    Server   ServerConfig   `yaml:"server"`
    Logging  LoggingConfig  `yaml:"logging"`
    Features FeatureFlags   `yaml:"features"`
}

type ServerConfig struct {
    Port         int           `yaml:"port" env:"SERVER_PORT" default:"8080"`
    ReadTimeout  time.Duration `yaml:"read_timeout" env:"READ_TIMEOUT" default:"30s"`
    WriteTimeout time.Duration `yaml:"write_timeout" env:"WRITE_TIMEOUT" default:"30s"`
}
```

#### Validation
```go
// ValidatorFunc validates a configuration struct
type ValidatorFunc func(interface{}) error

// ValidationError represents configuration validation errors
type ValidationError struct {
    Field   string  // Field name
    Value   interface{}  // Invalid value
    Message string  // Error description
}
```

### Data Flow
1. Load YAML file → parse into map[string]interface{}
2. Load environment variables → overlay onto map
3. Apply struct defaults → fill missing values
4. Unmarshal map into typed struct
5. Validate struct → return errors if invalid

---

## 2. Logger Package Data Model

### Core Types

#### Logger
```go
// Logger wraps slog.Logger with convenience methods
type Logger struct {
    handler slog.Handler   // Underlying slog handler
    level   Level          // Minimum log level
    fields  []slog.Attr    // Contextual fields
}

// Level represents log severity
type Level int

const (
    LevelDebug Level = iota
    LevelInfo
    LevelWarn
    LevelError
)
```

#### Configuration
```go
// Config configures logger behavior
type Config struct {
    Level      Level       // Minimum log level
    Output     io.Writer   // Output destination (os.Stdout, file, etc.)
    AddSource  bool        // Include source file/line in logs
    TimeFormat string      // Timestamp format (default: RFC3339)
}
```

#### Log Entry (JSON output)
```json
{
  "time": "2025-12-24T10:30:00Z",
  "level": "INFO",
  "msg": "server started",
  "port": 8080,
  "correlation_id": "abc-123",
  "component": "http-server",
  "source": "server.go:45"
}
```

### Context Integration
```go
// Context keys for correlation IDs
type correlationIDKey struct{}

// WithCorrelationID adds correlation ID to context
func WithCorrelationID(ctx context.Context, id string) context.Context

// ExtractCorrelationID retrieves correlation ID from context
func ExtractCorrelationID(ctx context.Context) string
```

---

## 3. Errors Package Data Model

### Core Types

#### Wrapped Error
```go
// wrappedError implements error with context
type wrappedError struct {
    msg    string          // Context message
    cause  error           // Underlying error
    fields map[string]interface{}  // Structured metadata
    stack  []uintptr       // Stack trace (optional)
}

// Error returns formatted error message
func (e *wrappedError) Error() string

// Unwrap returns the underlying error (for errors.Is/As)
func (e *wrappedError) Unwrap() error
```

#### Error Options
```go
// Option configures error creation
type Option func(*wrappedError)

// WithField adds structured metadata to error
func WithField(key string, value interface{}) Option

// WithStack captures stack trace
func WithStack() Option
```

#### Multi-Error
```go
// MultiError aggregates multiple errors
type MultiError struct {
    errors []error  // Underlying errors
}

// Error returns concatenated error messages
func (m *MultiError) Error() string

// Unwrap returns slice of errors (for errors.Is/As)
func (m *MultiError) Unwrap() []error
```

#### Error Types (for classification)
```go
// Common error types for type checking
var (
    ErrNotFound      = errors.New("not found")
    ErrUnauthorized  = errors.New("unauthorized")
    ErrInvalidInput  = errors.New("invalid input")
    ErrInternal      = errors.New("internal error")
)
```

### Error Metadata Structure
```go
// Metadata attached to errors
type Metadata map[string]interface{}

// Example:
{
    "user_id": "12345",
    "operation": "update_profile",
    "timestamp": "2025-12-24T10:30:00Z"
}
```

---

## 4. HTTP Utils Package Data Model

### Core Types

#### RFC 7807 Problem Details
```go
// ProblemDetail represents RFC 7807 error response
type ProblemDetail struct {
    Type     string                 `json:"type"`                // URI reference
    Title    string                 `json:"title"`               // Human-readable summary
    Status   int                    `json:"status"`              // HTTP status code
    Detail   string                 `json:"detail,omitempty"`    // Detailed explanation
    Instance string                 `json:"instance,omitempty"`  // Request URI
    Extra    map[string]interface{} `json:"-"`                   // Extension fields
}
```

#### Middleware
```go
// Middleware wraps an http.Handler with additional behavior
type Middleware func(http.Handler) http.Handler

// Chain composes multiple middleware
func Chain(h http.Handler, middleware ...Middleware) http.Handler
```

#### Request Parser
```go
// ParseJSON decodes JSON request body into target struct
func ParseJSON[T any](r *http.Request, maxBytes int64) (T, error)

// ValidateRequest applies validation rules
type ValidateFunc[T any] func(T) error
```

#### Response Writer
```go
// WriteProblem writes RFC 7807 problem detail as JSON
func WriteProblem(w http.ResponseWriter, problem ProblemDetail)

// WriteJSON writes JSON response
func WriteJSON(w http.ResponseWriter, status int, data interface{})
```

### JSON Request/Response Example
```json
// Request
{
  "email": "user@example.com",
  "name": "John Doe"
}

// Success Response
{
  "id": "12345",
  "email": "user@example.com",
  "created_at": "2025-12-24T10:30:00Z"
}

// Error Response (RFC 7807)
{
  "type": "https://example.com/errors/validation-error",
  "title": "Validation Error",
  "status": 400,
  "detail": "Field 'email' must be a valid email address",
  "instance": "/api/users"
}
```

---

## 5. Server Package Data Model

### Core Types

#### Server
```go
// Server wraps net/http.Server with lifecycle management
type Server struct {
    config     Config
    httpServer *http.Server
    router     *http.ServeMux
    middleware []Middleware
    metrics    *Metrics
    health     *HealthChecker
    shutdown   chan os.Signal
}

// Config configures the HTTP server
type Config struct {
    Port         int
    ReadTimeout  time.Duration
    WriteTimeout time.Duration
    IdleTimeout  time.Duration
    TLS          *TLSConfig  // Optional TLS configuration
}

// TLSConfig configures TLS
type TLSConfig struct {
    CertFile string  // Path to certificate
    KeyFile  string  // Path to private key
    MinVersion uint16  // Minimum TLS version (e.g., tls.VersionTLS12)
}
```

#### Health Check
```go
// HealthChecker manages health check state
type HealthChecker struct {
    checks map[string]HealthCheckFunc
    mu     sync.RWMutex
}

// HealthCheckFunc performs a single health check
type HealthCheckFunc func(context.Context) error

// HealthStatus represents overall health
type HealthStatus struct {
    Status    string              `json:"status"`    // "healthy" or "unhealthy"
    Timestamp time.Time           `json:"timestamp"`
    Checks    map[string]CheckResult `json:"checks"`
}

// CheckResult represents individual check result
type CheckResult struct {
    Status  string `json:"status"`   // "pass" or "fail"
    Message string `json:"message,omitempty"`
}
```

#### Metrics
```go
// Metrics tracks HTTP server metrics
type Metrics struct {
    RequestsTotal     atomic.Uint64  // Total requests
    RequestDuration   *Histogram     // Request duration histogram
    ActiveConnections atomic.Int64   // Current active connections
    ErrorsTotal       atomic.Uint64  // Total errors (5xx responses)
}

// Histogram tracks duration distribution
type Histogram struct {
    buckets []float64  // Bucket boundaries
    counts  []atomic.Uint64  // Counts per bucket
    sum     atomic.Uint64    // Total sum
    count   atomic.Uint64    // Total count
}
```

### Prometheus Metrics Format (Text)
```text
# HELP http_requests_total Total number of HTTP requests
# TYPE http_requests_total counter
http_requests_total{method="GET",status="200"} 1234

# HELP http_request_duration_seconds HTTP request latency
# TYPE http_request_duration_seconds histogram
http_request_duration_seconds_bucket{le="0.01"} 100
http_request_duration_seconds_bucket{le="0.1"} 450
http_request_duration_seconds_bucket{le="+Inf"} 1234
http_request_duration_seconds_sum 123.45
http_request_duration_seconds_count 1234

# HELP http_active_connections Current active HTTP connections
# TYPE http_active_connections gauge
http_active_connections 42
```

### Health Check Response (JSON)
```json
{
  "status": "healthy",
  "timestamp": "2025-12-24T10:30:00Z",
  "checks": {
    "database": {
      "status": "pass",
      "message": "connected"
    },
    "cache": {
      "status": "pass",
      "message": "redis available"
    }
  }
}
```

---

## 6. Cross-Package Data Flow

### Configuration Flow
```
1. config.Load() → ServerConfig
2. logger.New(cfg.Logging) → Logger
3. server.New(cfg.Server, logger) → Server
```

### Request Processing Flow
```
1. HTTP Request → Server
2. Middleware Chain → Logging, Metrics, Recovery
3. Handler → Business Logic
4. Error → httputils.ProblemDetail
5. Response → JSON or RFC 7807
6. Logger → Request log with correlation ID
7. Metrics → Update counters/histograms
```

### Error Propagation Flow
```
1. Low-level error (e.g., DB error)
2. errors.Wrap(err, "context", WithField("user_id", id))
3. Propagate up call stack
4. HTTP handler catches error
5. httputils.NewProblem() → RFC 7807 response
6. logger.Error("request failed", "error", err)
```

---

## 7. Relationship Diagram

```
┌──────────────────────────────────────────────────────────────┐
│                        Server Package                        │
│  ┌────────────┐  ┌─────────────┐  ┌────────────┐           │
│  │   Server   │──│HealthChecker│  │  Metrics   │           │
│  └─────┬──────┘  └─────────────┘  └────────────┘           │
└────────┼─────────────────────────────────────────────────────┘
         │ uses
    ┌────▼──────────┐
    │  HTTP Utils   │─────────┐
    │  Package      │         │
    └───────────────┘         │ uses
         │ uses               │
    ┌────▼──────────┐    ┌────▼────────┐
    │  Errors       │    │   Logger    │
    │  Package      │    │   Package   │
    └───────────────┘    └─────┬───────┘
                              │ uses
                         ┌────▼────────┐
                         │   Config    │
                         │   Package   │
                         └─────────────┘
```

---

## 8. Type Constraints and Validation Rules

### Config Package
- Port: 1-65535
- Timeout: > 0
- Required fields must be present
- Type conversions must succeed

### Logger Package
- Level: DEBUG, INFO, WARN, ERROR only
- Output: Must be non-nil io.Writer
- Fields: Must be JSON-serializable

### Errors Package
- Cause: Must implement error interface
- Fields: Must be JSON-serializable
- Stack: Optional, captured at error creation

### HTTP Utils Package
- ProblemDetail.Status: Valid HTTP status code (100-599)
- ProblemDetail.Type: Valid URI or URI reference
- Request body: Max size limit enforced
- JSON: Valid UTF-8

### Server Package
- Port: 1-65535
- Timeouts: > 0
- TLS: If enabled, cert/key files must exist
- Health checks: Non-blocking, timeout enforced

---

## Summary

This data model provides:
1. **Type safety**: Strongly-typed structs throughout
2. **Immutability**: Configuration immutable after load
3. **Thread safety**: Metrics use atomics, logger thread-safe
4. **Extensibility**: Options pattern, middleware composition
5. **Standards compliance**: RFC 7807, Prometheus format, slog
6. **Minimal allocations**: Struct-based errors, sync.Pool for buffers
7. **Testability**: Interfaces for dependency injection
