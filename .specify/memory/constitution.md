<!--
Sync Impact Report:
- Version change: NEW → 1.0.0
- Constitution created with 7 core principles focused on code quality, testing, and performance
- Principles added:
  1. Modularity & Reusability
  2. Code Maintainability
  3. Test-Driven Development (TDD)
  4. Testing Standards & Coverage
  5. Performance Requirements
  6. Performance Monitoring & Profiling
  7. Code Review & Quality Gates
- Templates status:
  ✅ plan-template.md - Constitution Check section aligned
  ✅ spec-template.md - Requirements sections support principle validation
  ✅ tasks-template.md - Testing phases align with TDD and testing standards
- Ratification date: Initial constitution creation (2025-12-24)
- Follow-up: None - all placeholders filled
-->

# Go Platform Constitution

## Core Principles

### I. Modularity & Reusability

Code MUST be organized into discrete, loosely-coupled modules with well-defined boundaries. Each module MUST have a single, clear responsibility and MUST NOT contain circular dependencies.

- Every component MUST be independently testable without requiring full system initialization
- Shared functionality MUST be extracted into reusable packages, not duplicated
- Public APIs MUST be minimal - expose only what external modules need
- Module boundaries MUST be enforced through package visibility (internal/ for private packages)
- Configuration MUST be injected, never hard-coded within modules

**Rationale**: Modular code enables parallel development, easier testing, and component replacement without cascading changes. Reusability reduces maintenance burden and ensures consistent behavior across the codebase.

### II. Code Maintainability

Code MUST prioritize readability and long-term maintainability over short-term convenience.

- Function length MUST NOT exceed 50 lines; complex functions MUST be decomposed
- Cyclomatic complexity MUST NOT exceed 10 per function
- Magic numbers and strings are PROHIBITED - use named constants or configuration
- Global mutable state is PROHIBITED except where explicitly justified
- Error messages MUST be descriptive, actionable, and include relevant context
- Comments MUST explain "why" not "what" - code should be self-documenting
- Public functions and exported types MUST have comprehensive documentation comments
- Deprecated code MUST be marked with deprecation notices and removal timelines

**Rationale**: Maintainable code reduces cognitive load, accelerates onboarding, and minimizes defect introduction during modifications. Clear code is correct code.

### III. Test-Driven Development (TDD) (NON-NEGOTIABLE)

All new features and bug fixes MUST follow strict Test-Driven Development practices.

- Tests MUST be written BEFORE implementation code
- Tests MUST fail initially, demonstrating they test the intended behavior
- Implementation proceeds ONLY after test failure is confirmed
- Red-Green-Refactor cycle is MANDATORY:
  1. **Red**: Write failing test
  2. **Green**: Write minimum code to pass test
  3. **Refactor**: Improve code while keeping tests green
- Test commits MUST be separate from implementation commits where practical
- User acceptance of test scenarios is REQUIRED before implementation begins

**Rationale**: TDD ensures requirements are testable, prevents scope creep, and creates a safety net for refactoring. Writing tests first clarifies intent and prevents implementation-driven test design.

### IV. Testing Standards & Coverage

Comprehensive testing MUST cover multiple levels with specific minimum thresholds.

**Test Types Required**:
- **Unit Tests**: MUST achieve minimum 80% code coverage
  - Test individual functions and methods in isolation
  - Use mocks/stubs for external dependencies
  - MUST execute in <1 second per test file

- **Integration Tests**: REQUIRED for all cross-module interactions
  - Test contracts between modules/services
  - Verify data flow through multiple layers
  - Test database interactions with test fixtures
  - MUST clean up all resources after execution

- **Contract Tests**: REQUIRED for all public APIs and service boundaries
  - Define expected request/response schemas
  - Validate backward compatibility on changes
  - Test error responses and edge cases

- **Performance Tests**: REQUIRED for critical paths (see Principle V)

**Coverage Requirements**:
- Overall code coverage MUST be ≥80%
- Critical business logic MUST achieve 100% branch coverage
- New code MUST NOT decrease overall coverage percentage
- Coverage reports MUST be generated on every CI run

**Test Quality Standards**:
- Tests MUST be deterministic - no flaky tests tolerated
- Tests MUST be isolated - no shared mutable state between tests
- Test names MUST clearly describe what is being tested and expected outcome
- Assertion messages MUST provide context for debugging failures

**Rationale**: Multi-layered testing catches defects at appropriate levels. Coverage thresholds ensure adequate safety nets while allowing pragmatic trade-offs. Test quality requirements prevent maintenance burden from unreliable tests.

### V. Performance Requirements

System performance MUST meet defined thresholds with continuous monitoring and validation.

**Latency Requirements**:
- API endpoints MUST respond within 200ms at p95 (95th percentile)
- Database queries MUST complete within 100ms at p95
- Background jobs MUST process items within defined SLA (job-specific)

**Throughput Requirements**:
- System MUST handle minimum 1000 requests/second sustained load
- Individual services MUST support horizontal scaling to meet demand
- Database connection pools MUST be sized for peak load + 20% headroom

**Resource Constraints**:
- Memory usage per service instance MUST NOT exceed 512MB under normal load
- Memory leaks are PROHIBITED - memory growth MUST be bounded
- CPU usage MUST remain below 70% at sustained peak load
- Database connection count MUST NOT exceed 80% of pool size under load

**Performance Testing Requirements**:
- Load tests MUST be executed before each release
- Performance regression tests MUST be part of CI pipeline for critical paths
- Benchmarks MUST be established for critical operations and tracked over time
- Performance degradation >10% MUST be investigated and justified

**Rationale**: Defined performance requirements prevent gradual degradation and enable architectural decisions based on measurable criteria. Proactive performance testing catches issues before production impact.

### VI. Performance Monitoring & Profiling

Performance characteristics MUST be observable and measurable in production.

**Instrumentation Requirements**:
- All HTTP handlers MUST emit request duration metrics
- Database operations MUST be instrumented with query duration and row counts
- External service calls MUST track latency and error rates
- Resource usage (CPU, memory, goroutines) MUST be exposed via metrics endpoint

**Logging Standards**:
- Structured logging (JSON) is REQUIRED for all production logs
- Log levels MUST be consistently applied: DEBUG, INFO, WARN, ERROR
- ERROR logs MUST include stack traces and relevant context
- Request tracing MUST include correlation IDs for distributed tracing
- Sensitive data MUST NOT be logged (credentials, PII, tokens)

**Profiling Requirements**:
- pprof endpoints MUST be available in non-production environments
- Memory profiles MUST be collected and analyzed when memory issues suspected
- CPU profiles MUST be collected for performance optimization efforts
- Continuous profiling SHOULD be enabled in production with sampling

**Alerting Requirements**:
- Alerts MUST be defined for SLA breaches (p95 latency, error rate)
- Resource exhaustion MUST trigger alerts (memory >80%, connection pool >80%)
- Alert fatigue MUST be avoided - alerts must be actionable

**Rationale**: Observable systems enable rapid diagnosis and resolution of performance issues. Structured logging and distributed tracing are essential for debugging complex distributed systems.

### VII. Code Review & Quality Gates

All code changes MUST pass mandatory quality gates before merging.

**Code Review Requirements**:
- ALL pull requests REQUIRE approval from at least one team member
- Reviewers MUST verify alignment with constitutional principles
- Reviewers MUST verify test coverage and test quality
- Security-sensitive changes REQUIRE security-focused review
- Performance-critical changes REQUIRE performance validation

**Automated Quality Gates** (CI Pipeline):
- All tests MUST pass (unit, integration, contract)
- Code coverage MUST meet threshold (≥80%)
- Linting MUST pass with zero violations
- Security scanning MUST pass (no high/critical vulnerabilities)
- Performance benchmarks MUST NOT regress >10%
- Build MUST succeed on all target platforms

**Pre-Merge Checklist**:
- [ ] Tests written and passing (TDD followed)
- [ ] Documentation updated (if public API changed)
- [ ] Performance impact assessed (if applicable)
- [ ] Security considerations reviewed
- [ ] Breaking changes documented and communicated
- [ ] Migration path provided (if breaking changes)

**Merge Criteria**:
- Squash commits for feature branches (clean history)
- Commit messages MUST follow conventional commits format
- No merge without passing all quality gates

**Rationale**: Systematic quality gates prevent defects from reaching production and maintain constitutional compliance. Code review ensures knowledge sharing and catches issues automated tools miss.

## Development Workflow

### Branch Strategy

- `main` branch MUST always be deployable and passing all tests
- Feature branches MUST be created from `main` for all changes
- Branch naming convention: `<type>/<short-description>` (e.g., `feature/user-auth`, `fix/memory-leak`)
- Long-lived feature branches are DISCOURAGED - use feature flags for incomplete work

### Continuous Integration

- CI MUST run on every push to feature branches
- CI MUST block merge if any quality gate fails
- CI pipeline MUST complete within 15 minutes (optimize if exceeded)
- Flaky tests MUST be fixed immediately or quarantined

### Release Process

- Semantic versioning (MAJOR.MINOR.PATCH) is MANDATORY
- Release notes MUST document all user-facing changes
- Database migrations MUST be backward compatible
- Rollback plan MUST be documented for each release

## Performance Benchmarking Standards

### Benchmark Requirements

- Benchmarks MUST be written for performance-critical operations
- Benchmarks MUST use Go's built-in testing.B framework
- Benchmark results MUST be tracked in CI and compared against baselines
- Performance regressions MUST be investigated before merge

### Example Benchmark Standards

```go
// Benchmarks MUST include b.ReportAllocs() to track allocations
// Benchmarks MUST run enough iterations to be statistically significant
// Benchmarks SHOULD avoid artificial optimization that doesn't reflect real usage
```

## Governance

This constitution supersedes all informal practices and historical precedent. Any violation MUST be explicitly justified with documented rationale and approved by the team.

**Amendment Process**:
- Constitutional amendments REQUIRE consensus from majority of active contributors
- Proposed amendments MUST include rationale and impact assessment
- Amendment proposals MUST be documented in pull requests for review
- Backward compatibility MUST be considered for all amendments

**Compliance**:
- All pull requests MUST be reviewed for constitutional compliance
- Violations discovered post-merge MUST be addressed in follow-up work
- Repeated violations indicate need for tooling/automation improvements
- Complexity that requires constitutional violations MUST be justified in design documents

**Enforcement**:
- CI/CD pipelines MUST enforce automated rules (coverage, linting, tests)
- Code reviews MUST verify non-automatable principles (modularity, maintainability)
- Team retrospectives SHOULD review constitutional adherence and effectiveness
- Constitution SHOULD be revisited quarterly for relevance and effectiveness

**Simplicity Principle**:
- When in doubt, choose the simpler solution
- Premature optimization is PROHIBITED
- Abstractions MUST be justified by concrete needs, not hypothetical futures
- YAGNI (You Aren't Gonna Need It) principle applies to all architectural decisions

**Version**: 1.0.0 | **Ratified**: 2025-12-24 | **Last Amended**: 2025-12-24
