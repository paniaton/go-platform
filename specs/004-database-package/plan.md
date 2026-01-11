# Implementation Plan: Database Connection & Configuration Management

**Branch**: `004-database-package` | **Date**: 2026-01-04 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/004-database-package/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Implement a database connection management package for PostgreSQL and Redis that provides connection pooling, configuration integration with the platform's config package, health checks, and helper functions for common database operations. The package will use pgx v5 for PostgreSQL and go-redis v9 for Redis, following TDD principles with 80%+ test coverage.

## Technical Context

**Language/Version**: Go 1.24+
**Primary Dependencies**: pgx v5 (jackc/pgx/v5), go-redis v9 (redis/go-redis/v9), platform config package
**Storage**: PostgreSQL 12+, Redis 6+
**Testing**: Go testing framework with testcontainers for integration tests
**Target Platform**: Linux server (containerized deployments)
**Project Type**: Library package (pkg/database)
**Performance Goals**: Health checks <100ms, Redis ops <5ms p95, PostgreSQL queries <100ms p95, handle 1000+ concurrent requests
**Constraints**: Auto-recovery within 30s, graceful shutdown within 30s, connection pool efficiency for concurrent access
**Scale/Scope**: Single package with ~2000 LOC, support for multiple database connections per application

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Principle I: Modularity & Reusability
- ✅ Package has single responsibility: database connection management
- ✅ No circular dependencies (standalone package, depends only on config package)
- ✅ Configuration injected via config package integration
- ✅ Public API minimal: connection initialization, health checks, helpers

### Principle II: Code Maintainability
- ✅ No magic numbers: pool defaults documented as constants
- ✅ Error messages will include context (connection params without credentials)
- ✅ Public functions will have comprehensive documentation

### Principle III: Test-Driven Development (NON-NEGOTIABLE)
- ✅ TDD mandatory: tests written before implementation
- ✅ Red-Green-Refactor cycle enforced in tasks
- ✅ Separate test commits planned

### Principle IV: Testing Standards & Coverage
- ✅ Target: 80% minimum code coverage
- ✅ Unit tests for helpers, config validation
- ✅ Integration tests with testcontainers for PostgreSQL/Redis
- ✅ Contract tests for connection interfaces

### Principle V: Performance Requirements
- ✅ Health checks <100ms target defined in spec (SC-005)
- ✅ Redis ops <5ms p95 defined in spec (SC-009)
- ✅ Connection pool handles 1000+ concurrent requests (SC-003)
- ✅ Resource constraints: pool sizing with headroom

### Principle VI: Performance Monitoring & Profiling
- ✅ Connection pool statistics exposed (FR-011)
- ✅ Integration with platform logger for structured logging
- ✅ Sensitive data (credentials) masked in logs (FR-005)

### Principle VII: Code Review & Quality Gates
- ✅ All code changes subject to standard PR process
- ✅ CI will enforce coverage, linting, tests

**Constitution Status**: ✅ PASSED - No violations. All principles satisfied.

## Project Structure

### Documentation (this feature)

```text
specs/004-database-package/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
pkg/database/
├── doc.go                    # Package documentation
├── errors.go                 # Error definitions
├── postgres.go               # PostgreSQL connection management
├── postgres_config.go        # PostgreSQL configuration structs
├── postgres_helpers.go       # PostgreSQL query helpers
├── postgres_health.go        # PostgreSQL health checks
├── postgres_tx.go            # Transaction helpers
├── redis.go                  # Redis connection management
├── redis_config.go           # Redis configuration structs
├── redis_helpers.go          # Redis operation helpers
├── redis_health.go           # Redis health checks
└── pool_stats.go             # Connection pool statistics

tests/database/
├── postgres_test.go          # PostgreSQL unit tests
├── postgres_integration_test.go  # PostgreSQL integration tests
├── redis_test.go             # Redis unit tests
├── redis_integration_test.go     # Redis integration tests
├── helpers_test.go           # Helper function tests
├── health_test.go            # Health check tests
└── testutil.go               # Test utilities and fixtures

examples/database-demo/
├── main.go                   # Example application
└── README.md                 # Example documentation
```

**Structure Decision**: Single library package under `pkg/database/` with separation between PostgreSQL and Redis functionality. Test organization mirrors source structure with dedicated integration test files using testcontainers. Example application demonstrates real-world usage patterns.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No violations - table not needed.
