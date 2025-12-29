# Implementation Plan: Core Library Packages

**Branch**: `001-core-library-packages` | **Date**: 2025-12-24 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-core-library-packages/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Build five foundational Go library packages (config, logger, errors, httputils, server) that are idiomatic, minimalistic, and prioritize standard libraries. These packages will be reusable across multiple projects and implement in dependency order: config → logger → errors → httputils → server. The library will support YAML configuration, JSON structured logging, Prometheus metrics, RFC 7807 error responses, and production-ready HTTP serving with graceful shutdown.

## Technical Context

**Language/Version**: Go 1.24+
**Primary Dependencies**:
- Standard library (encoding/json, net/http, log/slog, errors, context, sync, time, os, io)
- gopkg.in/yaml.v3 (YAML parsing - only external dependency, well-established and minimal)
- No other external dependencies for initial implementation

**Storage**: N/A (library packages, not a service)
**Testing**: Go's built-in testing framework (testing package), table-driven tests, testify/assert for assertions
**Target Platform**: Linux, macOS, Windows (cross-platform server applications)
**Project Type**: Single library project with multiple packages
**Performance Goals**:
- Configuration loading: <100ms for 1000 settings
- Logging throughput: 10,000 msgs/sec
- HTTP server: 1,000 req/s with p95 <10ms
- Error wrapping overhead: <1μs per operation

**Constraints**:
- Minimize external dependencies (standard library first)
- Each package API surface ≤10 exported types/functions
- Thread-safe by default
- Zero-allocation paths for hot code (logging, error wrapping)
- TLS optional but fully supported

**Scale/Scope**:
- Designed for microservices handling 1,000-10,000 req/s
- Support 100+ concurrent configurations
- Handle services with 10-50 HTTP endpoints

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### I. Modularity & Reusability ✅
- **Status**: PASS
- **Evidence**: Five independent packages with clear boundaries (config, logger, errors, httputils, server)
- **Evidence**: Each package is independently testable
- **Evidence**: Dependency order prevents circular dependencies (config → logger → errors → httputils → server)
- **Evidence**: Configuration injection pattern (not hardcoded)

### II. Code Maintainability ✅
- **Status**: PASS
- **Evidence**: Go's idioms naturally enforce simplicity and readability
- **Evidence**: Standard library usage reduces cognitive load
- **Evidence**: Exported functions will have godoc comments
- **Evidence**: No magic values - configuration-driven behavior

### III. Test-Driven Development (TDD) ✅
- **Status**: PASS - MANDATORY
- **Evidence**: TDD will be followed for all package implementation
- **Evidence**: Tests written before implementation for each user story
- **Evidence**: Table-driven tests for comprehensive coverage

### IV. Testing Standards & Coverage ✅
- **Status**: PASS
- **Requirements**:
  - Unit tests: ≥80% coverage using Go's testing package
  - Integration tests: Cross-package interaction tests (e.g., logger + config, server + httputils)
  - Contract tests: HTTP API contract tests for server package
  - Performance tests: Benchmarks using testing.B for critical paths
- **Implementation**: Go's built-in `go test`, `go test -cover`, `go test -bench`

### V. Performance Requirements ✅
- **Status**: PASS
- **Alignment**:
  - API endpoints <200ms p95: Server package with request timeouts
  - 1000 req/s throughput: HTTP server design goal
  - Logging 10,000 msgs/sec: Structured logger with buffered I/O
  - Memory <512MB: Library design (actual usage depends on consumer)
  - CPU <70%: Efficient standard library usage, goroutine pooling

### VI. Performance Monitoring & Profiling ✅
- **Status**: PASS
- **Alignment**:
  - JSON structured logging: Logger package requirement
  - Prometheus metrics: Server package /metrics endpoint
  - Correlation IDs: Logger package contextual logging
  - pprof support: Server package will expose net/http/pprof in dev mode

### VII. Code Review & Quality Gates ✅
- **Status**: PASS
- **Implementation**:
  - All tests must pass: `go test ./...`
  - Coverage ≥80%: `go test -cover`
  - Linting: `golangci-lint run` (staticcheck, gosimple, govet)
  - Security: `gosec` for security scanning
  - Benchmarks tracked: Performance regression detection

### Additional Constitutional Compliance

**Simplicity Principle** ✅
- Standard library first, minimal external dependencies (only gopkg.in/yaml.v3)
- YAGNI: No premature abstractions, build what's needed

**Performance Benchmarking Standards** ✅
- Go's testing.B framework for all benchmarks
- b.ReportAllocs() to track allocations
- Benchmark suite in each package

## Project Structure

### Documentation (this feature)

```text
specs/001-core-library-packages/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (Go stdlib research, best practices)
├── data-model.md        # Phase 1 output (package structures, types)
├── quickstart.md        # Phase 1 output (getting started guide)
├── contracts/           # Phase 1 output (API contracts, examples)
│   ├── config-api.md
│   ├── logger-api.md
│   ├── errors-api.md
│   ├── httputils-api.md
│   └── server-api.md
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
# Go library structure
pkg/
├── config/
│   ├── config.go        # Configuration loading and validation
│   ├── loader.go        # Multi-source loader (file, env, defaults)
│   ├── validator.go     # Field validation logic
│   └── config_test.go   # Unit tests
├── logger/
│   ├── logger.go        # Structured JSON logger
│   ├── level.go         # Log level filtering
│   ├── context.go       # Contextual logging with correlation IDs
│   └── logger_test.go   # Unit tests
├── errors/
│   ├── errors.go        # Error wrapping and context
│   ├── types.go         # Error type checking
│   ├── aggregate.go     # Multi-error aggregation
│   └── errors_test.go   # Unit tests
├── httputils/
│   ├── request.go       # JSON request parsing, validation
│   ├── response.go      # RFC 7807 error responses
│   ├── middleware.go    # Middleware composition
│   ├── negotiate.go     # Content negotiation
│   └── httputils_test.go # Unit tests
└── server/
    ├── server.go        # HTTP server with lifecycle
    ├── health.go        # Health check endpoints
    ├── metrics.go       # Prometheus metrics
    ├── shutdown.go      # Graceful shutdown logic
    └── server_test.go   # Unit tests

tests/
├── integration/
│   ├── config_logger_test.go    # Config + Logger integration
│   ├── server_full_test.go      # Full server integration
│   └── middleware_chain_test.go # Middleware integration
└── contract/
    ├── server_api_test.go        # Server API contracts
    └── health_metrics_test.go    # Health/metrics contracts

examples/
├── basic-server/       # Example: minimal HTTP server
├── configured-logger/  # Example: logger with config
└── full-stack/         # Example: all packages together

docs/
├── architecture.md     # Architecture decision records
├── config.md           # Configuration package guide
├── logger.md           # Logger package guide
├── errors.md           # Error handling guide
├── httputils.md        # HTTP utilities guide
└── server.md           # Server package guide

go.mod                  # Go module definition
go.sum                  # Dependency checksums
README.md               # Project overview
LICENSE                 # License file
```

**Structure Decision**: Go library structure with `pkg/` for public packages, `tests/` for integration/contract tests, `examples/` for usage demonstrations, and `docs/` for comprehensive guides. This structure:
- Follows Go community conventions
- Enables independent package usage (import individual packages)
- Separates unit tests (alongside code) from integration tests
- Provides clear examples for library consumers
- Supports godoc generation for API documentation

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No constitutional violations. All principles are satisfied:
- Modularity: Five independent packages
- Maintainability: Go idioms, standard library
- TDD: Mandatory for implementation
- Testing: ≥80% coverage with multiple test types
- Performance: Benchmarks and performance tests required
- Monitoring: Structured logs, Prometheus metrics
- Quality Gates: Comprehensive CI checks
