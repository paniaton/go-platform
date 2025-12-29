# Architecture: Core Library Packages

**Last Updated**: 2025-12-25
**Status**: In Development

## Overview

The Go Platform Core Library Packages provide foundational building blocks for building production-ready services in Go. The architecture follows a layered dependency model with minimal external dependencies.

## Design Principles

1. **Standard Library First**: Prioritize Go standard library over external dependencies
2. **Minimal API Surface**: Each package exports ≤10 public types/functions
3. **Type Safety**: Leverage Go generics and strong typing
4. **Thread Safety**: All packages are safe for concurrent use
5. **Zero-Allocation Paths**: Optimize hot code paths (logging, error wrapping)
6. **Configuration Injection**: No hard-coded values, all behavior configurable

## Package Dependency Graph

```
config (US1)
   ↓
logger (US2)    errors (US3)
   ↓                ↓
   └──→ httputils (US4) ←──┘
           ↓
        server (US5)
```

### Dependency Rules

- **No Circular Dependencies**: Enforced by implementation order
- **Independent Packages**: config and errors have no inter-package dependencies
- **Layered Architecture**: Higher layers depend on lower layers, never reverse

## Package Responsibilities

### Config Package (`pkg/config/`)

**Purpose**: Multi-source configuration loading with validation and type safety

**Key Components**:
- `Loader[T]`: Generic configuration loader with source merging
- `Source`: Interface for pluggable configuration sources (YAML, env, defaults)
- `ValidationError`: Structured validation error reporting

**Design Decisions**:
- Uses reflection for struct tag parsing (`yaml`, `env`, `default`)
- Precedence: Environment variables > File > Defaults
- Immutable after load (thread-safe reads)

**External Dependencies**: `gopkg.in/yaml.v3` (YAML parsing only)

### Logger Package (`pkg/logger/`)

**Purpose**: Structured JSON logging with correlation IDs and performance

**Key Components**:
- `Logger`: Wrapper around `log/slog` with convenience methods
- `Level`: Log severity levels (Debug, Info, Warn, Error)
- Correlation ID context integration

**Design Decisions**:
- Built on `log/slog` (Go 1.21+ standard library)
- JSON output format for log aggregation systems
- `sync.Pool` for buffer reuse (zero-allocation in hot paths)
- Context-aware correlation ID extraction

**External Dependencies**: None (stdlib only)

### Errors Package (`pkg/errors/`)

**Purpose**: Error wrapping with context and structured metadata

**Key Components**:
- `wrappedError`: Error implementation with message, cause, fields
- `MultiError`: Error aggregation (implements `Unwrap() []error`)
- Options pattern for metadata attachment

**Design Decisions**:
- Compatible with stdlib `errors.Is` and `errors.As`
- Struct-based errors (minimal allocation overhead)
- Optional stack trace capture for debugging

**External Dependencies**: None (stdlib only)

### HTTP Utils Package (`pkg/httputils/`)

**Purpose**: HTTP request/response utilities and RFC 7807 error responses

**Key Components**:
- `ProblemDetail`: RFC 7807 Problem Details struct
- `ParseJSON[T]`: Generic JSON request parser with size limits
- `Middleware`: Handler wrapping for cross-cutting concerns
- Middleware implementations: Logging, Recovery, Timeout

**Design Decisions**:
- RFC 7807 compliance for API errors (`application/problem+json`)
- Generic `ParseJSON` for compile-time type safety
- Middleware composition via function wrapping
- `http.MaxBytesReader` for DoS protection

**External Dependencies**: None (stdlib only)

### Server Package (`pkg/server/`)

**Purpose**: Production-ready HTTP server with lifecycle management

**Key Components**:
- `Server`: Wraps `net/http.Server` with enhanced features
- `HealthChecker`: Concurrent-safe health check management
- `Metrics`: Prometheus text format metrics (counters, histograms)
- Graceful shutdown with context timeout

**Design Decisions**:
- Uses `http.ServeMux` for routing (stdlib, minimal)
- Signal handling for graceful shutdown (SIGTERM, SIGINT)
- Optional TLS support (configurable)
- Prometheus text format (no client library dependency)
- `pprof` endpoints in development mode only

**External Dependencies**: None (stdlib only)

## Cross-Cutting Concerns

### Testing Strategy

**Unit Tests**: Alongside code as `*_test.go` files
- Table-driven tests for comprehensive coverage
- Target: >80% coverage per package

**Integration Tests**: `tests/integration/`
- Config + Logger integration
- Server + all packages full stack
- Middleware chain behavior

**Contract Tests**: `tests/contract/`
- Server API contract validation
- Health check response format
- Metrics endpoint Prometheus compliance

**Benchmarks**: In package `*_test.go` files
- Performance regression detection
- Allocation tracking with `b.ReportAllocs()`

### Performance Optimizations

1. **Logger**: `sync.Pool` for JSON encoding buffers
2. **Errors**: Struct-based errors (stack allocation eligible)
3. **Server Metrics**: Atomic operations (lock-free counters)
4. **Config**: One-time parsing, immutable after load

### Security Considerations

1. **Input Validation**: Max body size limits in `ParseJSON`
2. **TLS Support**: Configurable minimum TLS version
3. **Sensitive Data**: Logger field filtering (no credential logging)
4. **Error Messages**: Don't expose internal details in RFC 7807 responses
5. **Panic Recovery**: Server recovers from handler panics without crashing

## Deployment Patterns

### As a Library

```go
import "github.com/yourorg/go-platform/pkg/config"
import "github.com/yourorg/go-platform/pkg/logger"
// ... use packages independently
```

### Full Stack Integration

```go
// Load config → Create logger → Create server → Start
cfg := config.Load[AppConfig]("config.yaml")
log := logger.New(cfg.Logging)
srv := server.New(cfg.Server, log)
srv.Start()
```

## Future Extensibility

### Config Package

- Additional format support via `Source` interface (JSON, TOML parsers)
- Remote configuration sources (etcd, Consul)
- Hot reloading with file watchers

### Logger Package

- Custom `slog.Handler` implementations for different outputs
- Sampling for high-volume logs

### Server Package

- HTTP/2 and HTTP/3 support (via stdlib updates)
- Rate limiting middleware
- Circuit breaker middleware

## Migration Path

### From Other Config Libraries

- Viper → Config: Define struct with tags, call `config.Load[T]()`
- envconfig → Config: Use `env:"VAR"` tags in structs

### From Other Logging Libraries

- zap → Logger: Replace `zap.Logger` with `logger.Logger`, use `Info(msg, key, val)` pattern
- logrus → Logger: Replace `logrus.Entry` with `logger.Logger.With()`

## Decision Records

### ADR-001: Why `log/slog` over zap/zerolog?

**Decision**: Use stdlib `log/slog` for logger implementation

**Rationale**:
- Standard library: No external dependency, guaranteed compatibility
- Performance: Comparable to zap in benchmarks, zero-allocation capable
- Stability: Part of Go stdlib, won't be deprecated

**Trade-offs**: Slightly lower performance than zap in extreme high-throughput scenarios (>100k msgs/sec)

### ADR-002: Why RFC 7807 for HTTP Errors?

**Decision**: Use RFC 7807 Problem Details for API error responses

**Rationale**:
- IETF standard (RFC 7807): Industry best practice
- Machine-readable: Consistent error structure for clients
- Human-friendly: Includes both `title` and `detail` fields

**Trade-offs**: Slightly more verbose than simple error messages, but improved debuggability

### ADR-003: Why Prometheus Text Format (not client library)?

**Decision**: Generate Prometheus metrics in text format directly

**Rationale**:
- No external dependency: Keeps library minimal
- Simple implementation: Text format is straightforward
- Full control: Custom metric types without library constraints

**Trade-offs**: Manual text formatting vs. client library convenience (acceptable for <10 metrics)

## References

- [Go Standard Library Documentation](https://pkg.go.dev/std)
- [RFC 7807: Problem Details for HTTP APIs](https://tools.ietf.org/html/rfc7807)
- [Prometheus Exposition Formats](https://prometheus.io/docs/instrumenting/exposition_formats/)
- [log/slog Package](https://pkg.go.dev/log/slog)
