# Research: Core Library Packages

**Date**: 2025-12-24
**Feature**: Core Library Packages (config, logger, errors, httputils, server)
**Purpose**: Research Go 1.24+ standard library capabilities, best practices, and minimal external dependencies for building idiomatic, production-ready library packages.

## Overview

This research document consolidates findings for implementing five core library packages in Go, prioritizing standard library usage and Go idioms while minimizing external dependencies.

---

## 1. Configuration Package Research

### Decision: Use struct tags + reflection for configuration mapping

**Rationale**:
- Go standard library approach for mapping (encoding/json uses same pattern)
- Type-safe at compile time via struct definitions
- Runtime validation via struct tags
- Familiar pattern to Go developers

**Implementation Approach**:
- Define configuration as Go structs with tags: `yaml:"field_name" env:"ENV_VAR" default:"value"`
- Use `gopkg.in/yaml.v3` for YAML parsing (only external dependency)
- Use `os.Getenv()` for environment variable override
- Reflection for merging sources with precedence

**Alternatives Considered**:
- **Viper library**: Rejected - heavyweight, many transitive dependencies
- **envconfig library**: Rejected - doesn't support YAML files
- **Custom parser**: Rejected - reinventing the wheel, error-prone

**Example API Design**:
```go
type Config struct {
    Port    int           `yaml:"port" env:"PORT" default:"8080"`
    Timeout time.Duration `yaml:"timeout" env:"TIMEOUT" default:"30s"`
}

cfg, err := config.Load[Config]("config.yaml")
```

**Standard Library Components**:
- `os.Open()`, `os.ReadFile()` - file I/O
- `os.Getenv()` - environment variables
- `reflect` - struct tag parsing
- `time.ParseDuration()` - duration parsing
- `strconv` - type conversions

---

## 2. Logger Package Research

### Decision: Wrap log/slog with JSON handler and contextual fields

**Rationale**:
- `log/slog` introduced in Go 1.21, stable in 1.24+
- Native structured logging support
- Zero-allocation in hot paths with slog.Logger
- JSON handler built-in
- Context integration for correlation IDs

**Implementation Approach**:
- Create wrapper around `slog.Logger` with convenience methods
- Use `slog.NewJSONHandler()` for JSON output
- Support `slog.With()` for contextual fields
- Level filtering via `slog.Level`
- Custom handler for correlation ID extraction from context

**Alternatives Considered**:
- **zap**: Rejected - external dependency, overkill for library
- **zerolog**: Rejected - external dependency
- **log (old stdlib)**: Rejected - no structured logging
- **Custom JSON encoder**: Rejected - slog is standard and proven

**Example API Design**:
```go
logger := logger.New(logger.Config{
    Level:  logger.LevelInfo,
    Output: os.Stdout,
})

logger.Info("server started", "port", 8080)
logger.WithContext(ctx).Error("request failed", "error", err)
```

**Standard Library Components**:
- `log/slog` - structured logging
- `encoding/json` - JSON encoding (via slog.JSONHandler)
- `context.Context` - correlation ID storage
- `io.Writer` - output abstraction
- `sync.Pool` - buffer pooling for performance

---

## 3. Error Package Research

### Decision: Extend standard errors package with wrapping helpers

**Rationale**:
- Go 1.13+ has built-in error wrapping via `fmt.Errorf("%w", err)`
- `errors.Is()` and `errors.As()` for type checking
- Lightweight approach: add convenience wrappers
- No need for heavy error libraries

**Implementation Approach**:
- Wrap `fmt.Errorf` for consistent wrapping
- Add structured metadata via custom error types
- Implement `errors.Join()` for multi-error aggregation (Go 1.20+)
- Support error classification (recoverable vs fatal)

**Alternatives Considered**:
- **pkg/errors**: Rejected - archived project, superseded by stdlib
- **hashicorp/go-multierror**: Rejected - external dep, errors.Join is sufficient
- **cockroachdb/errors**: Rejected - too heavyweight

**Example API Design**:
```go
err := errors.Wrap(originalErr, "failed to process request",
    errors.WithField("user_id", userID),
    errors.WithField("operation", "update"),
)

if errors.Is(err, ErrNotFound) {
    // handle not found
}
```

**Standard Library Components**:
- `errors` - wrapping, Is, As, Join
- `fmt.Errorf` - error formatting with %w
- No external dependencies needed

---

## 4. HTTP Utils Package Research

### Decision: RFC 7807 Problem Details with net/http utilities

**Rationale**:
- RFC 7807 is IETF standard for HTTP API errors
- `net/http` provides all necessary primitives
- `encoding/json` for request/response parsing
- Middleware via `http.Handler` wrapping

**Implementation Approach**:
- Implement RFC 7807 struct with json tags
- Request parser using `json.NewDecoder()`
- Middleware via handler wrapping pattern
- Content negotiation via Accept header parsing

**Alternatives Considered**:
- **gorilla/mux**: Rejected - routing not needed, too heavy
- **chi**: Rejected - external dep for minimal routing
- **Custom RFC 7807 lib**: Rejected - simple enough to implement

**Example API Design**:
```go
// RFC 7807 error response
problemDetail := httputils.NewProblem(
    http.StatusBadRequest,
    "Invalid input",
    "validation-error",
).WithDetail("Field 'email' is required")

httputils.WriteProblem(w, problemDetail)

// Middleware
handler = httputils.Chain(handler,
    httputils.Logging(logger),
    httputils.Recovery(),
)
```

**Standard Library Components**:
- `net/http` - HTTP server, handlers, requests, responses
- `encoding/json` - JSON parsing
- `io` - request body reading
- `strings` - header parsing

---

## 5. Server Package Research

### Decision: net/http.Server with graceful shutdown and metrics

**Rationale**:
- `net/http.Server` provides production-ready HTTP server
- Built-in TLS support via `ListenAndServeTLS`
- Graceful shutdown via `Shutdown(ctx)`
- Metrics via Prometheus text format (simple, standard library compatible)

**Implementation Approach**:
- Wrap `http.Server` with lifecycle management
- Graceful shutdown using `context.WithTimeout`
- Health endpoint: simple JSON response
- Prometheus metrics: text format generation (no client lib needed for basic metrics)
- Panic recovery via middleware
- Request timeout via `http.TimeoutHandler`

**Alternatives Considered**:
- **Prometheus client_golang**: Acceptable for metrics, but adds dependency. For minimal library, implement text format directly
- **Custom HTTP server**: Rejected - net/http is battle-tested
- **fasthttp**: Rejected - not idiomatic Go, compatibility issues

**Example API Design**:
```go
srv := server.New(server.Config{
    Port:         8080,
    ReadTimeout:  30 * time.Second,
    WriteTimeout: 30 * time.Second,
    TLS:          server.TLSConfig{...}, // optional
})

srv.Handle("/api/users", userHandler)
srv.EnableHealthCheck("/health")
srv.EnableMetrics("/metrics")

// Graceful shutdown
go srv.Start()
<-srv.WaitForShutdown()
```

**Standard Library Components**:
- `net/http` - HTTP server, handlers, TLS
- `context` - request context, shutdown signaling
- `os/signal` - signal handling (SIGTERM, SIGINT)
- `sync` - waitgroups, mutexes for metrics
- `time` - timeouts, durations
- `runtime` - goroutine counts, memory stats

---

## 6. Testing Strategy Research

### Decision: Table-driven tests with stdlib + minimal testify

**Rationale**:
- Table-driven tests are idiomatic Go
- `testing.T` and `testing.B` cover all needs
- `testify/assert` optional for readability, minimal dependency
- Subtests via `t.Run()` for organization

**Implementation Approach**:
- Unit tests: table-driven with `t.Run(tc.name, func(t *testing.T){})`
- Integration tests: `httptest.Server` for HTTP testing
- Benchmarks: `testing.B` with `b.ReportAllocs()`
- Coverage: `go test -cover -coverprofile=coverage.out`
- Race detection: `go test -race`

**Example Test Pattern**:
```go
func TestConfigLoad(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    Config
        wantErr bool
    }{
        {"valid yaml", "port: 8080", Config{Port: 8080}, false},
        {"invalid yaml", "port: abc", Config{}, true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := Load(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
            }
            if !reflect.DeepEqual(got, tt.want) {
                t.Errorf("Load() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

**Standard Library Components**:
- `testing` - test framework
- `testing/iotest` - I/O testing utilities
- `net/http/httptest` - HTTP testing
- `reflect.DeepEqual` - comparison

---

## 7. Performance Optimization Research

### Decision: Zero-allocation techniques + profiling

**Rationale**:
- Go's escape analysis minimizes heap allocations
- sync.Pool for buffer reuse
- Pre-allocate slices with known capacity
- Avoid `interface{}` in hot paths

**Best Practices**:
1. **Logger**: Use sync.Pool for buffer reuse in JSON encoding
2. **Error wrapping**: Struct-based errors (no allocations for metadata)
3. **HTTP handlers**: Reuse buffers for request/response
4. **Metrics**: Atomic counters (lock-free)

**Profiling Tools** (standard library):
- `runtime/pprof` - CPU and memory profiling
- `net/http/pprof` - HTTP interface to profiler
- `go test -bench` - benchmarking
- `go test -benchmem` - memory allocations

**Example Benchmark**:
```go
func BenchmarkLoggerInfo(b *testing.B) {
    logger := New(Config{Level: LevelInfo, Output: io.Discard})
    b.ResetTimer()
    b.ReportAllocs()

    for i := 0; i < b.N; i++ {
        logger.Info("test message", "key", "value")
    }
}
```

---

## 8. Dependency Management Research

### Decision: Go modules with minimal external dependencies

**Rationale**:
- Go modules (`go.mod`) is standard dependency management
- Semantic versioning for library releases
- Only one external dependency: `gopkg.in/yaml.v3`

**go.mod structure**:
```go
module github.com/yourorg/go-platform

go 1.24

require (
    gopkg.in/yaml.v3 v3.0.1
)

// Optional test dependencies
require (
    github.com/stretchr/testify v1.8.4 // optional, for assertions
)
```

**Rationale for gopkg.in/yaml.v3**:
- YAML not in standard library (unlike JSON)
- gopkg.in/yaml.v3 is de facto standard, stable, minimal
- No transitive dependencies
- Well-maintained

---

## 9. Security Best Practices Research

### Decision: Secure defaults, input validation, TLS support

**Implementation**:
1. **Configuration**: Validate all inputs, reject invalid values
2. **Logger**: Never log sensitive data (use field filtering)
3. **Errors**: Don't expose internal details in error messages
4. **HTTP Utils**: Validate request size limits, JSON depth
5. **Server**: Support TLS 1.2+, configurable cipher suites

**Standard Library Security Features**:
- `crypto/tls` - TLS configuration
- `crypto/rand` - secure random numbers
- `net/http.MaxBytesReader` - request size limits
- `html.EscapeString` - XSS prevention (if needed)

**Security Scanning**:
- `gosec` - security-focused linting
- `go list -m all` - dependency audit
- OWASP dependency check integration

---

## 10. Documentation Best Practices Research

### Decision: Godoc + examples + architecture docs

**Implementation**:
1. **Package-level docs**: Overview in doc.go
2. **Function docs**: Godoc comments for all exported functions
3. **Examples**: Executable examples via `Example` functions
4. **Architecture**: Markdown docs in docs/

**Example godoc**:
```go
// Package config provides configuration loading from multiple sources
// with validation and type safety.
//
// Configuration can be loaded from YAML files, environment variables,
// and default values with automatic precedence handling.
//
// Example:
//
//  type AppConfig struct {
//      Port int `yaml:"port" env:"PORT" default:"8080"`
//  }
//
//  cfg, err := config.Load[AppConfig]("config.yaml")
package config
```

**Standard Library**:
- `go doc` - documentation viewer
- `godoc` - documentation server
- `testing` - executable examples

---

## Summary of Key Decisions

| Component | Decision | Primary Stdlib Packages | External Deps |
|-----------|----------|------------------------|---------------|
| **Config** | Struct tags + reflection | os, reflect, strconv, time | gopkg.in/yaml.v3 |
| **Logger** | log/slog wrapper | log/slog, encoding/json, context | None |
| **Errors** | Extend stdlib errors | errors, fmt | None |
| **HTTP Utils** | RFC 7807 + net/http | net/http, encoding/json | None |
| **Server** | net/http.Server wrapper | net/http, context, os/signal | None (Prometheus text format) |
| **Testing** | Table-driven + stdlib | testing, net/http/httptest | testify (optional) |
| **Performance** | sync.Pool + profiling | sync, runtime/pprof | None |
| **Security** | TLS + validation | crypto/tls, net/http | gosec (tooling) |

---

## Implementation Order Validation

Based on research, the dependency order remains valid:

1. **config** → No dependencies on other packages ✅
2. **logger** → Depends on config for configuration ✅
3. **errors** → Independent, but logger can use for error logging ✅
4. **httputils** → Depends on errors (RFC 7807), logger (request logging) ✅
5. **server** → Depends on all: config, logger, errors, httputils ✅

---

## Next Steps

1. Proceed to Phase 1: Data model design
2. Define package APIs in contracts/
3. Create quickstart guide
4. Begin TDD implementation (tests first!)
