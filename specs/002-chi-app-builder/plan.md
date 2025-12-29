# Implementation Plan: Chi App Builder

**Branch**: `002-chi-app-builder` | **Date**: 2025-12-28 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/002-chi-app-builder/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

The Chi App Builder provides developers with an opinionated application builder that integrates HTTP routing (using Chi router), configuration loading, structured logging, error handling, and server lifecycle management into a cohesive, easy-to-use API. The builder follows a fail-fast pattern with immutable configuration after Start(), supports dependency injection for external services, and provides pre-built middleware for common cross-cutting concerns (logging, panic recovery, CORS, request tracing). The implementation will extend the existing core library packages (config, logger, errors, httputils, server) with a new application builder layer that reduces boilerplate code by 70% and enables developers to create production-ready applications in under 20 lines of code.

## Technical Context

**Language/Version**: Go 1.24.1 (matches existing core library packages)
**Primary Dependencies**:
- Chi router v5+ (github.com/go-chi/chi/v5) for HTTP routing
- Existing core library packages: config, logger, errors, httputils, server
- testify v1.11.1 (already used in core packages) for testing

**Storage**: N/A (application builder doesn't manage storage; dependencies can be injected by developers)
**Testing**: Go's built-in testing package with testify assertions, following TDD methodology
**Target Platform**: Server-side applications (Linux, macOS, Windows)
**Project Type**: Single library package extending existing platform
**Performance Goals**:
- Application initialization: <500ms for typical configurations
- Request handling: 1,000+ req/sec with p95 latency <15ms
- Middleware overhead: <2ms per request
- Boilerplate reduction: 70% compared to manual setup

**Constraints**:
- Must integrate seamlessly with existing core library packages
- Must maintain idiomatic, minimalistic design philosophy
- Immutable configuration after Start() (fail-fast pattern)
- No built-in authentication (hooks only)
- Type-safe dependency injection

**Scale/Scope**:
- Single package (`pkg/server/app.go` per user request) with builder pattern
- Support for 5 user stories (initialization, routes, middleware, lifecycle, dependencies)
- 25 functional requirements across 5 priority levels
- 10 edge cases to handle

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### I. Modularity & Reusability
- ✅ **PASS**: Application builder will be a single, focused package (`pkg/server/app.go`) with clear responsibility
- ✅ **PASS**: Reuses existing core library packages (config, logger, errors, httputils, server)
- ✅ **PASS**: Public API minimal - exposes only Builder and Application types
- ✅ **PASS**: Configuration injected via builder pattern, not hard-coded
- ✅ **PASS**: Independently testable without full system initialization (dependency injection supports mocking)

### II. Code Maintainability
- ✅ **PASS**: Will follow function length limits (<50 lines) and complexity limits (cyclomatic <10)
- ✅ **PASS**: No magic numbers - default values defined as named constants
- ✅ **PASS**: No global mutable state - builder pattern encapsulates all state
- ✅ **PASS**: Error messages will be descriptive with context (per FR-004, FR-009, FR-024)
- ✅ **PASS**: Public functions will have comprehensive documentation comments

### III. Test-Driven Development (TDD)
- ✅ **PASS**: Implementation will follow strict TDD (Red-Green-Refactor cycle)
- ✅ **PASS**: Tests written before implementation code
- ✅ **PASS**: User acceptance scenarios already defined in spec (25 acceptance scenarios)
- ✅ **PASS**: Separate test commits from implementation commits

### IV. Testing Standards & Coverage
- ✅ **PASS**: Target 80%+ code coverage (consistent with core library packages: 89.7% average)
- ✅ **PASS**: Unit tests for builder logic, route registration, middleware chaining
- ✅ **PASS**: Integration tests for lifecycle management, dependency injection
- ✅ **PASS**: Contract tests not applicable (internal library, not public API service)
- ✅ **PASS**: Performance tests required (initialization <500ms, 1000+ req/sec)

### V. Performance Requirements
- ✅ **PASS**: Defined targets align with constitution:
  - Initialization: <500ms (well under constitution's 200ms API target)
  - Request handling: p95 <15ms (better than constitution's 200ms)
  - Throughput: 1,000+ req/sec (meets constitution's 1000 req/s minimum)
- ✅ **PASS**: Middleware overhead <2ms ensures minimal impact
- ✅ **PASS**: Memory usage will be minimal (builder creates lightweight wrapper)

### VI. Performance Monitoring & Profiling
- ✅ **PASS**: Will integrate with existing logger package for structured logging
- ✅ **PASS**: Built-in logging middleware (FR-011) emits request duration metrics
- ✅ **PASS**: Request tracing with correlation IDs (FR-011)
- ✅ **PASS**: Sensitive data protection (authentication hooks only, no built-in credentials)

### VII. Code Review & Quality Gates
- ✅ **PASS**: Will follow existing PR/review process
- ✅ **PASS**: CI pipeline will enforce 80% coverage threshold
- ✅ **PASS**: Linting with golangci-lint (consistent with core packages)
- ✅ **PASS**: Performance benchmarks will be tracked

**Overall Assessment**: ✅ **PASS** - No constitutional violations. Design aligns with all core principles.

## Project Structure

### Documentation (this feature)

```text
specs/[###-feature]/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
pkg/server/
├── app.go              # NEW: Application builder (Builder struct, Application struct)
├── app_test.go         # NEW: Unit tests for builder and application
├── middleware.go       # NEW: Built-in middleware (logging, recovery, CORS, tracing)
├── middleware_test.go  # NEW: Middleware tests
├── server.go           # EXISTING: Core server implementation (from 001-core-library-packages)
├── server_test.go      # EXISTING: Server tests
├── doc.go              # EXISTING: Package documentation
└── README.md           # EXISTING: Package README

examples/
└── chi-app/            # NEW: Example application using the builder
    ├── main.go         # Demonstrates builder API usage
    ├── config.yaml     # Sample configuration
    └── README.md       # Example documentation

docs/
└── app-builder.md      # NEW: Comprehensive guide for application builder
```

**Structure Decision**: This is a library extension feature that adds the application builder to the existing `pkg/server` package (per user request: "Add the app.go file inside the package called server"). The builder wraps Chi router integration with the existing core library packages. We're adding:

1. **Core Implementation** (`pkg/server/app.go`):
   - `Builder` struct with fluent API methods
   - `Application` struct with config, logger, server (*Server), router (http.Handler) as requested
   - Route registration methods
   - Dependency injection support
   - Lifecycle management (Start, Shutdown)

2. **Middleware** (`pkg/server/middleware.go`):
   - Logging middleware (FR-011)
   - Recovery middleware (FR-012)
   - CORS middleware (FR-013)
   - Request tracing middleware

3. **Tests** (following TDD):
   - Unit tests for builder pattern
   - Integration tests for lifecycle and dependencies
   - Performance benchmarks

4. **Examples & Documentation**:
   - Working example application
   - Comprehensive guide showing all features

## Complexity Tracking

**No constitutional violations** - this section is not applicable. All design decisions align with core principles.
