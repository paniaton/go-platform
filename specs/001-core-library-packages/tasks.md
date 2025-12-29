# Tasks: Core Library Packages

**Input**: Design documents from `/specs/001-core-library-packages/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Tests**: TDD is MANDATORY for this feature. Tests must be written FIRST and must FAIL before implementation begins.

**Organization**: Tasks are grouped by user story (package) to enable independent implementation and testing in dependency order: config → logger → errors → httputils → server.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story/package this task belongs to (e.g., US1=config, US2=logger, etc.)
- Include exact file paths in descriptions

## Path Conventions

- Go library structure: `pkg/` for public packages, `tests/` for integration/contract tests
- Unit tests: alongside code as `*_test.go`
- Examples: `examples/` directory

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic Go module structure

- [X] T001 Create project structure with pkg/, tests/, examples/, docs/ directories
- [X] T002 Initialize Go module with go.mod (go 1.24+) and add gopkg.in/yaml.v3 dependency
- [X] T003 [P] Configure golangci-lint with staticcheck, gosimple, govet, and gosec
- [X] T004 [P] Setup .gitignore with Go-specific patterns (vendor/, *.test, *.out, .idea/, *.log, .env*)
- [X] T005 [P] Create README.md with project overview and quick start
- [X] T006 [P] Create LICENSE file (if not exists)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T007 Setup testing framework with table-driven test patterns in go.mod (testing, testify/assert)
- [X] T008 Create test utilities for httptest server in tests/testutils/http.go
- [X] T009 [P] Setup benchmark harness with performance baselines in tests/benchmarks/
- [X] T010 [P] Create architecture documentation template in docs/architecture.md

**Checkpoint**: Foundation ready - user story implementation can now begin in dependency order

---

## Phase 3: User Story 1 - Configuration Management (Priority: P1) 🎯 MVP

**Goal**: Implement config package for loading and validating application configuration from multiple sources (YAML files, environment variables, defaults)

**Independent Test**: Create a configuration structure, load values from YAML file and environment variables, validate required fields, verify precedence (env > file > defaults), and confirm defaults are applied correctly.

### Tests for User Story 1 (TDD - WRITE FIRST) ⚠️

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [X] T011 [P] [US1] Contract test for config.Load() API in pkg/config/config_test.go
- [X] T012 [P] [US1] Table-driven tests for YAML parsing in pkg/config/loader_test.go
- [X] T013 [P] [US1] Table-driven tests for environment variable override in pkg/config/loader_test.go
- [X] T014 [P] [US1] Table-driven tests for default value application in pkg/config/config_test.go
- [X] T015 [P] [US1] Table-driven tests for validation errors in pkg/config/validator_test.go
- [X] T016 [P] [US1] Benchmark test for config loading (target: <100ms for 1000 settings) in pkg/config/config_test.go

### Implementation for User Story 1

- [X] T017 [US1] Create config package structure with doc.go in pkg/config/
- [X] T018 [US1] Implement Loader struct with generic type parameter in pkg/config/loader.go
- [X] T019 [US1] Implement YAML source loader using gopkg.in/yaml.v3 in pkg/config/loader.go
- [X] T020 [US1] Implement environment variable source with reflection in pkg/config/loader.go
- [X] T021 [US1] Implement default value application using struct tags in pkg/config/loader.go
- [X] T022 [US1] Implement configuration precedence merging (env > file > defaults) in pkg/config/loader.go
- [X] T023 [US1] Implement ValidationError type in pkg/config/config.go
- [X] T024 [US1] Implement field validation logic with clear error messages in pkg/config/config.go
- [X] T025 [US1] Implement public Load[T]() function with options pattern in pkg/config/config.go
- [X] T026 [US1] Add godoc comments to all exported functions and types in pkg/config/
- [X] T027 [US1] Verify all tests pass with >80% coverage

### Documentation for User Story 1

- [X] T028 [P] [US1] Create config package guide in docs/config.md
- [X] T029 [P] [US1] Create basic config example in examples/basic-config/main.go

**Checkpoint**: At this point, config package should be fully functional and independently testable

---

## Phase 4: User Story 2 - Structured Logging (Priority: P2)

**Goal**: Implement logger package with structured JSON logging, log levels, contextual fields, and correlation ID support

**Independent Test**: Create logger instance, write log messages at different levels, verify structured fields are captured, confirm log output format is JSON, validate log level filtering works, and test correlation ID extraction from context.

**Dependencies**: Depends on config package (US1) for logger configuration

### Tests for User Story 2 (TDD - WRITE FIRST) ⚠️

- [ ] T030 [P] [US2] Contract test for logger.New() API in pkg/logger/logger_test.go
- [ ] T031 [P] [US2] Table-driven tests for log level filtering in pkg/logger/level_test.go
- [ ] T032 [P] [US2] Table-driven tests for structured field logging in pkg/logger/logger_test.go
- [ ] T033 [P] [US2] Table-driven tests for contextual logging with correlation IDs in pkg/logger/context_test.go
- [ ] T034 [P] [US2] Table-driven tests for JSON output format validation in pkg/logger/logger_test.go
- [ ] T035 [P] [US2] Benchmark test for logging throughput (target: 10,000 msgs/sec) in pkg/logger/logger_test.go

### Implementation for User Story 2

- [ ] T036 [US2] Create logger package structure with doc.go in pkg/logger/
- [ ] T037 [US2] Implement Logger struct wrapping slog.Logger in pkg/logger/logger.go
- [ ] T038 [US2] Implement Level type and constants (Debug, Info, Warn, Error) in pkg/logger/level.go
- [ ] T039 [US2] Implement Config struct for logger configuration in pkg/logger/logger.go
- [ ] T040 [US2] Implement New() function with slog.NewJSONHandler in pkg/logger/logger.go
- [ ] T041 [US2] Implement Debug(), Info(), Warn(), Error() methods with structured fields in pkg/logger/logger.go
- [ ] T042 [US2] Implement With() method for contextual fields using slog.With() in pkg/logger/logger.go
- [ ] T043 [US2] Implement correlation ID context functions (WithCorrelationID, ExtractCorrelationID) in pkg/logger/context.go
- [ ] T044 [US2] Implement WithContext() method to extract correlation ID from context in pkg/logger/context.go
- [ ] T045 [US2] Add godoc comments to all exported functions and types in pkg/logger/
- [ ] T046 [US2] Verify all tests pass with >80% coverage

### Documentation for User Story 2

- [ ] T047 [P] [US2] Create logger package guide in docs/logger.md
- [ ] T048 [P] [US2] Create logger with config example in examples/configured-logger/main.go

**Checkpoint**: At this point, config and logger packages should both work independently

---

## Phase 5: User Story 3 - Error Handling and Wrapping (Priority: P3)

**Goal**: Implement errors package for creating, wrapping, and propagating errors with context and structured metadata

**Independent Test**: Create errors, wrap them with additional context, unwrap to access root causes, check error types using errors.Is/As, verify error messages contain all context, and test multi-error aggregation.

**Dependencies**: Independent of other packages but can integrate with logger for enhanced error logging

### Tests for User Story 3 (TDD - WRITE FIRST) ⚠️

- [ ] T049 [P] [US3] Contract test for errors.Wrap() and errors.New() API in pkg/errors/errors_test.go
- [ ] T050 [P] [US3] Table-driven tests for error wrapping with context in pkg/errors/errors_test.go
- [ ] T051 [P] [US3] Table-driven tests for error unwrapping (errors.Is/As compatibility) in pkg/errors/types_test.go
- [ ] T052 [P] [US3] Table-driven tests for structured metadata attachment in pkg/errors/errors_test.go
- [ ] T053 [P] [US3] Table-driven tests for multi-error aggregation with errors.Join in pkg/errors/aggregate_test.go
- [ ] T054 [P] [US3] Benchmark test for error wrapping overhead (target: <1μs per operation) in pkg/errors/errors_test.go

### Implementation for User Story 3

- [ ] T055 [US3] Create errors package structure with doc.go in pkg/errors/
- [ ] T056 [US3] Implement wrappedError struct with msg, cause, and fields in pkg/errors/errors.go
- [ ] T057 [US3] Implement Error() method for wrappedError in pkg/errors/errors.go
- [ ] T058 [US3] Implement Unwrap() method for errors.Is/As compatibility in pkg/errors/errors.go
- [ ] T059 [US3] Implement Option type and WithField(), WithFields() functions in pkg/errors/errors.go
- [ ] T060 [US3] Implement Wrap() function with options pattern in pkg/errors/errors.go
- [ ] T061 [US3] Implement New() function for creating errors with metadata in pkg/errors/errors.go
- [ ] T062 [US3] Implement MultiError type with Unwrap() []error in pkg/errors/aggregate.go
- [ ] T063 [US3] Implement Join() function for error aggregation in pkg/errors/aggregate.go
- [ ] T064 [US3] Re-export stdlib errors.Is and errors.As for convenience in pkg/errors/types.go
- [ ] T065 [US3] Define common error sentinels (ErrNotFound, ErrUnauthorized, etc.) in pkg/errors/types.go
- [ ] T066 [US3] Add godoc comments to all exported functions and types in pkg/errors/
- [ ] T067 [US3] Verify all tests pass with >80% coverage

### Documentation for User Story 3

- [ ] T068 [P] [US3] Create errors package guide in docs/errors.md
- [ ] T069 [P] [US3] Add error handling example to examples/

**Checkpoint**: At this point, config, logger, and errors packages should all work independently

---

## Phase 6: User Story 4 - HTTP Utilities (Priority: P4)

**Goal**: Implement httputils package for JSON request/response handling, RFC 7807 error responses, middleware composition, and common HTTP operations

**Independent Test**: Simulate HTTP requests, parse JSON bodies with validation, generate RFC 7807 error responses, apply middleware chain, verify execution order, and test content negotiation.

**Dependencies**: Depends on errors package (US3) for consistent error responses and logger package (US2) for request logging

### Tests for User Story 4 (TDD - WRITE FIRST) ⚠️

- [ ] T070 [P] [US4] Contract test for httputils.ParseJSON() and WriteJSON() API in pkg/httputils/httputils_test.go
- [ ] T071 [P] [US4] Contract test for RFC 7807 ProblemDetail structure in pkg/httputils/response_test.go
- [ ] T072 [P] [US4] Table-driven tests for JSON request parsing with size limits in pkg/httputils/request_test.go
- [ ] T073 [P] [US4] Table-driven tests for RFC 7807 error response generation in pkg/httputils/response_test.go
- [ ] T074 [P] [US4] Table-driven tests for middleware composition and execution order in pkg/httputils/middleware_test.go
- [ ] T075 [P] [US4] Integration test for middleware chain with httptest in tests/integration/middleware_chain_test.go

### Implementation for User Story 4

- [ ] T076 [US4] Create httputils package structure with doc.go in pkg/httputils/
- [ ] T077 [US4] Implement ParseJSON[T]() function with MaxBytesReader in pkg/httputils/request.go
- [ ] T078 [US4] Implement WriteJSON() function for JSON responses in pkg/httputils/response.go
- [ ] T079 [US4] Implement ProblemDetail struct following RFC 7807 in pkg/httputils/response.go
- [ ] T080 [US4] Implement NewProblem() function with builder pattern in pkg/httputils/response.go
- [ ] T081 [US4] Implement WithDetail() and WithInstance() methods on ProblemDetail in pkg/httputils/response.go
- [ ] T082 [US4] Implement WriteProblem() function with application/problem+json content type in pkg/httputils/response.go
- [ ] T083 [US4] Implement Middleware type and Chain() function in pkg/httputils/middleware.go
- [ ] T084 [US4] Implement Logging() middleware using logger package in pkg/httputils/middleware.go
- [ ] T085 [US4] Implement Recovery() middleware for panic handling in pkg/httputils/middleware.go
- [ ] T086 [US4] Implement Timeout() middleware using http.TimeoutHandler in pkg/httputils/middleware.go
- [ ] T087 [US4] Add godoc comments to all exported functions and types in pkg/httputils/
- [ ] T088 [US4] Verify all tests pass with >80% coverage

### Documentation for User Story 4

- [ ] T089 [P] [US4] Create httputils package guide in docs/httputils.md
- [ ] T090 [P] [US4] Add HTTP utilities example to examples/

**Checkpoint**: At this point, all foundation packages (config, logger, errors, httputils) should work independently

---

## Phase 7: User Story 5 - HTTP Server (Priority: P5)

**Goal**: Implement server package with production-ready HTTP server, graceful shutdown, health checks, metrics, middleware support, and lifecycle management

**Independent Test**: Start server, make HTTP requests, verify middleware execution, trigger graceful shutdown, check health endpoints return correct status, verify metrics are tracked, and confirm timeout handling works.

**Dependencies**: Depends on ALL previous packages (config for server settings, logger for request logging, errors for error handling, httputils for request processing)

### Tests for User Story 5 (TDD - WRITE FIRST) ⚠️

- [ ] T091 [P] [US5] Contract test for server.New() and lifecycle methods API in pkg/server/server_test.go
- [ ] T092 [P] [US5] Contract test for health check response format in tests/contract/health_metrics_test.go
- [ ] T093 [P] [US5] Contract test for Prometheus metrics format in tests/contract/health_metrics_test.go
- [ ] T094 [P] [US5] Table-driven tests for graceful shutdown behavior in pkg/server/shutdown_test.go
- [ ] T095 [P] [US5] Table-driven tests for health check registration and execution in pkg/server/health_test.go
- [ ] T096 [P] [US5] Table-driven tests for metrics collection (requests, latency, errors) in pkg/server/metrics_test.go
- [ ] T097 [P] [US5] Integration test for full server lifecycle with httptest in tests/integration/server_full_test.go
- [ ] T098 [P] [US5] Benchmark test for server throughput (target: 1,000 req/s with p95 <10ms) in pkg/server/server_test.go

### Implementation for User Story 5

- [ ] T099 [US5] Create server package structure with doc.go in pkg/server/
- [ ] T100 [US5] Implement Config struct with port, timeouts, and optional TLS in pkg/server/server.go
- [ ] T101 [US5] Implement TLSConfig struct for TLS configuration in pkg/server/server.go
- [ ] T102 [US5] Implement Server struct wrapping http.Server in pkg/server/server.go
- [ ] T103 [US5] Implement New() function to create server with logger in pkg/server/server.go
- [ ] T104 [US5] Implement Handle() and HandleFunc() methods for route registration in pkg/server/server.go
- [ ] T105 [US5] Implement Use() method for global middleware in pkg/server/server.go
- [ ] T106 [US5] Implement Start() method with ListenAndServe/ListenAndServeTLS in pkg/server/server.go
- [ ] T107 [US5] Implement HealthChecker struct with concurrent-safe map in pkg/server/health.go
- [ ] T108 [US5] Implement EnableHealthCheck() method with health endpoint handler in pkg/server/health.go
- [ ] T109 [US5] Implement AddHealthCheck() method for registering checks in pkg/server/health.go
- [ ] T110 [US5] Implement health check HTTP handler with JSON response in pkg/server/health.go
- [ ] T111 [US5] Implement Metrics struct with atomic counters and histogram in pkg/server/metrics.go
- [ ] T112 [US5] Implement EnableMetrics() method with Prometheus text format handler in pkg/server/metrics.go
- [ ] T113 [US5] Implement metrics middleware to track requests, latency, errors in pkg/server/metrics.go
- [ ] T114 [US5] Implement graceful shutdown with context.WithTimeout in pkg/server/shutdown.go
- [ ] T115 [US5] Implement WaitForShutdown() method with signal handling (SIGTERM, SIGINT) in pkg/server/shutdown.go
- [ ] T116 [US5] Implement panic recovery middleware in server lifecycle in pkg/server/server.go
- [ ] T117 [US5] Add godoc comments to all exported functions and types in pkg/server/
- [ ] T118 [US5] Verify all tests pass with >80% coverage

### Documentation for User Story 5

- [ ] T119 [P] [US5] Create server package guide in docs/server.md
- [ ] T120 [P] [US5] Create full-stack example using all packages in examples/full-stack/main.go

**Checkpoint**: All user stories (packages) should now be independently functional and fully integrated

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple packages and final validation

- [ ] T121 [P] Run golangci-lint across all packages and fix issues
- [ ] T122 [P] Run gosec security scanner and address vulnerabilities
- [ ] T123 [P] Verify test coverage is >80% for all packages with go test -cover
- [ ] T124 [P] Run benchmarks and verify performance targets are met
- [ ] T125 [P] Create integration test for config + logger interaction in tests/integration/config_logger_test.go
- [ ] T126 [P] Update architecture.md with implementation details in docs/architecture.md
- [ ] T127 [P] Create comprehensive README.md with installation and quick start
- [ ] T128 [P] Validate all examples in examples/ directory run successfully
- [ ] T129 [P] Run quickstart.md validation and update if needed
- [ ] T130 Code cleanup: remove dead code, optimize imports, format with gofmt
- [ ] T131 Final verification: run go test ./... and ensure all tests pass

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phases 3-7)**: MUST follow strict dependency order:
  1. **User Story 1 (config)**: Depends on Foundational - No dependencies on other stories
  2. **User Story 2 (logger)**: Depends on US1 (config) for logger configuration
  3. **User Story 3 (errors)**: Depends on Foundational - Independent of other stories
  4. **User Story 4 (httputils)**: Depends on US2 (logger) and US3 (errors)
  5. **User Story 5 (server)**: Depends on US1 (config), US2 (logger), US3 (errors), US4 (httputils)
- **Polish (Phase 8)**: Depends on all user stories being complete

### User Story Dependencies

```
config (US1)
   ↓
logger (US2)    errors (US3)
   ↓                ↓
   └──→ httputils (US4) ←──┘
           ↓
        server (US5)
```

### Within Each User Story

- Tests MUST be written and FAIL before implementation (TDD)
- Tests can run in parallel (all marked [P])
- Implementation tasks follow logical order (package structure → types → functions → validation)
- Story complete with all tests passing before moving to next story

### Parallel Opportunities

- **Setup tasks** (T003, T004, T005, T006): Can run in parallel
- **Foundational tasks** (T009, T010): Can run in parallel
- **Tests within each story**: All test tasks marked [P] can run in parallel
- **Documentation tasks**: Can run in parallel with implementation (but after contract is stable)
- **Polish tasks**: Most marked [P] can run in parallel

---

## Parallel Example: User Story 1 (Config Package)

```bash
# Step 1: Launch all tests in parallel (they will fail initially - TDD):
Task T011: Contract test for config.Load() API
Task T012: Table-driven tests for YAML parsing
Task T013: Table-driven tests for environment variable override
Task T014: Table-driven tests for default value application
Task T015: Table-driven tests for validation errors
Task T016: Benchmark test for config loading

# Step 2: Implement in sequence (some dependencies):
Task T017: Create config package structure
Task T018: Implement Loader struct
Task T019-T026: Implement core functionality

# Step 3: Verify tests pass
Task T027: All tests pass with >80% coverage

# Step 4: Documentation (parallel):
Task T028: Create config package guide
Task T029: Create basic config example
```

---

## Implementation Strategy

### Sequential Delivery (Single Developer)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational
3. Complete Phase 3: User Story 1 (config) → **Test independently**
4. Complete Phase 4: User Story 2 (logger) → **Test independently**
5. Complete Phase 5: User Story 3 (errors) → **Test independently**
6. Complete Phase 6: User Story 4 (httputils) → **Test independently**
7. Complete Phase 7: User Story 5 (server) → **Test independently**
8. Complete Phase 8: Polish

**MVP Milestone**: After Phase 3 (config package), you have a usable configuration library

### Parallel Team Strategy

With 2-3 developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (config)
   - Developer B: Start User Story 3 (errors) - independent path
   - Developer A completes config, moves to User Story 2 (logger)
   - Developer A completes logger, moves to User Story 4 (httputils) with Developer B
   - Developers integrate for User Story 5 (server)

---

## Notes

- **[P] tasks**: Different files, no dependencies - safe to parallelize
- **[Story] label**: Maps task to specific user story (US1=config, US2=logger, US3=errors, US4=httputils, US5=server)
- **TDD is mandatory**: Write tests first, see them fail, then implement
- Each package should be independently completable and testable
- Verify tests fail before implementing (red-green-refactor)
- Run go test ./... frequently to catch issues early
- Use go test -bench to verify performance targets
- Commit after each completed user story or logical group
- Stop at any checkpoint to validate story independently

---

## Total Task Count

- **Setup**: 6 tasks
- **Foundational**: 4 tasks
- **User Story 1 (Config)**: 19 tasks (6 tests + 11 implementation + 2 docs)
- **User Story 2 (Logger)**: 19 tasks (6 tests + 11 implementation + 2 docs)
- **User Story 3 (Errors)**: 19 tasks (6 tests + 13 implementation + 2 docs, includes MultiError)
- **User Story 4 (HTTP Utils)**: 21 tasks (6 tests + 13 implementation + 2 docs)
- **User Story 5 (Server)**: 30 tasks (8 tests + 20 implementation + 2 docs)
- **Polish**: 11 tasks

**Total**: 131 tasks

**Parallel Opportunities Identified**:
- Setup: 4 parallel tasks
- Foundational: 2 parallel tasks
- Each user story: 5-8 parallel test tasks + 2 parallel doc tasks
- Polish: 9 parallel tasks

**Suggested MVP Scope**: Phase 1 (Setup) + Phase 2 (Foundational) + Phase 3 (User Story 1 - Config Package) = **Minimum viable configuration library** (29 tasks)
