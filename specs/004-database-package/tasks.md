---

description: "Task list for database package implementation"
---

# Tasks: Database Connection & Configuration Management

**Input**: Design documents from `/specs/004-database-package/`
**Prerequisites**: plan.md (required), spec.md (required for user stories)

**Tests**: Tests are MANDATORY following TDD principles (Constitution Principle III). All tests must be written BEFORE implementation and must FAIL initially.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3, US4)
- Include exact file paths in descriptions

## Path Conventions

- **Package**: `pkg/database/` at repository root
- **Tests**: `tests/database/` at repository root
- **Examples**: `examples/database-demo/` at repository root

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [x] T001 Create pkg/database/ directory structure
- [x] T002 Create tests/database/ directory structure
- [x] T003 Create examples/database-demo/ directory structure
- [x] T004 Add dependencies to go.mod: pgx v5 (github.com/jackc/pgx/v5), go-redis v9 (github.com/redis/go-redis/v9), testcontainers-go
- [x] T005 [P] Create pkg/database/doc.go with package documentation
- [x] T006 [P] Create pkg/database/.gitignore if needed for local test data

**Checkpoint**: Directory structure created, dependencies added

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T007 Create pkg/database/errors.go with all error definitions (connection errors, validation errors, pool errors)
- [x] T008 [P] Write unit tests for error definitions in tests/database/errors_test.go
- [x] T009 Create pkg/database/pool_stats.go with PoolStats struct and methods for exposing connection pool statistics
- [x] T010 [P] Write unit tests for pool_stats.go in tests/database/pool_stats_test.go
- [x] T011 Create tests/database/testutil.go with helper functions for test container setup (PostgreSQL and Redis)
- [x] T012 Verify go.mod has all required dependencies and run go mod tidy

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - PostgreSQL Connection Management (Priority: P1) 🎯 MVP

**Goal**: Establish and manage PostgreSQL database connections with connection pooling, health checks, and graceful shutdown

**Independent Test**: Configure database credentials, establish connection, execute SELECT 1, verify connection closes properly

### Tests for User Story 1 (TDD - Write FIRST, Ensure FAIL)

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T013 [P] [US1] Write unit tests for PostgreSQL configuration validation in tests/database/postgres_config_test.go (test missing fields, invalid values, default values)
- [x] T014 [P] [US1] Write unit tests for connection pool creation in tests/database/postgres_test.go (test successful connection, invalid credentials, connection string format)
- [x] T015 [P] [US1] Write integration test for PostgreSQL connection lifecycle in tests/database/postgres_integration_test.go using testcontainers (test connect, query, close)
- [x] T016 [P] [US1] Write integration test for connection pool concurrent access in tests/database/postgres_integration_test.go (test 100 concurrent queries)
- [x] T017 [P] [US1] Write unit tests for PostgreSQL health check in tests/database/postgres_health_test.go

**Verify all tests FAIL before proceeding to implementation**

### Implementation for User Story 1

- [x] T018 [P] [US1] Create pkg/database/postgres_config.go with PostgresConfig struct (host, port, database, user, password, SSL mode, pool settings with defaults: MinConns=2, MaxConns=25, IdleTime=30m, Lifetime=1h)
- [x] T019 [P] [US1] Implement config validation in postgres_config.go (check required fields, validate SSL mode)
- [x] T020 [US1] Create pkg/database/postgres.go with NewPostgresPool function (takes PostgresConfig, returns *pgxpool.Pool, error)
- [x] T021 [US1] Implement connection string builder in postgres.go with SSL mode support (disable, require, verify-ca, verify-full)
- [x] T022 [US1] Implement connection pool initialization with pgxpool.Config in postgres.go
- [x] T023 [US1] Add credential masking in PostgresConfig String() method
- [x] T024 [US1] Create pkg/database/postgres_health.go with PostgresHealth function (takes context, *pgxpool.Pool, returns error)
- [x] T025 [US1] Implement health check with SELECT 1 query and timeout in postgres_health.go
- [x] T026 [US1] Add Close method for graceful pool shutdown in postgres.go
- [x] T027 [US1] Implement pool statistics exposure in postgres.go using pgxpool.Stat (active, idle, wait count)
- [x] T028 [US1] Add comprehensive error messages with context (no credential exposure) in postgres.go

**Run all User Story 1 tests - must all PASS**

**Checkpoint**: PostgreSQL connection management fully functional - can connect, pool connections, health check, graceful shutdown

---

## Phase 4: User Story 2 - Redis Connection Management (Priority: P2)

**Goal**: Connect to Redis for caching and session storage with automatic reconnection, key operations, and health checks

**Independent Test**: Configure Redis credentials, establish connection, perform SET/GET on test key, verify TTL functionality

### Tests for User Story 2 (TDD - Write FIRST, Ensure FAIL)

- [x] T029 [P] [US2] Write unit tests for Redis configuration validation in tests/database/redis_config_test.go (test missing fields, invalid values, default reconnection settings)
- [x] T030 [P] [US2] Write unit tests for Redis client creation in tests/database/redis_test.go (test successful connection, invalid credentials, connection options)
- [x] T031 [P] [US2] Write integration test for Redis connection lifecycle in tests/database/redis_integration_test.go using testcontainers (test connect, PING, close)
- [x] T032 [P] [US2] Write integration test for Redis SET/GET/DEL operations in tests/database/redis_integration_test.go (test basic operations, TTL)
- [x] T033 [P] [US2] Write integration test for Redis automatic reconnection in tests/database/redis_integration_test.go (test connection failure recovery)
- [x] T034 [P] [US2] Write unit tests for Redis health check in tests/database/redis_health_test.go

**Verify all tests FAIL before proceeding to implementation**

### Implementation for User Story 2

- [x] T035 [P] [US2] Create pkg/database/redis_config.go with RedisConfig struct (host, port, password, database number, max retries, dial timeout, read timeout, write timeout)
- [x] T036 [P] [US2] Implement config validation in redis_config.go (check required fields)
- [x] T037 [US2] Create pkg/database/redis.go with NewRedisClient function (takes RedisConfig, returns *redis.Client, error)
- [x] T038 [US2] Implement Redis client initialization with redis.Options in redis.go
- [x] T039 [US2] Configure automatic reconnection with retry strategy in redis.go
- [x] T040 [US2] Add credential masking in RedisConfig String() method
- [x] T041 [US2] Create pkg/database/redis_health.go with RedisHealth function (takes context, *redis.Client, returns error)
- [x] T042 [US2] Implement health check with PING command and timeout in redis_health.go
- [x] T043 [US2] Add Close method for graceful client shutdown in redis.go
- [x] T044 [US2] Add comprehensive error messages with context (no credential exposure) in redis.go

**Run all User Story 2 tests - must all PASS**

**Checkpoint**: Redis connection management fully functional - can connect, auto-reconnect, perform operations, health check

---

## Phase 5: User Story 3 - Configuration Loading (Priority: P3)

**Goal**: Define database configuration structs compatible with platform config package, with validation and secure credential handling

**Independent Test**: Define config struct, use config package to populate, verify sensitive values masked in logs

### Tests for User Story 3 (TDD - Write FIRST, Ensure FAIL)

- [ ] T045 [P] [US3] Write unit tests for config struct tag validation in tests/database/postgres_config_test.go (verify struct tags for config package)
- [ ] T046 [P] [US3] Write unit tests for config struct tag validation in tests/database/redis_config_test.go (verify struct tags for config package)
- [ ] T047 [P] [US3] Write unit tests for default value application in tests/database/postgres_config_test.go (test pool defaults applied correctly)
- [ ] T048 [P] [US3] Write integration test for config package integration in tests/database/config_integration_test.go (test loading from env vars via config package)
- [ ] T049 [P] [US3] Write unit tests for sensitive field masking in tests/database/postgres_config_test.go and tests/database/redis_config_test.go (verify String() masks passwords)

**Verify all tests FAIL before proceeding to implementation**

### Implementation for User Story 3

- [ ] T050 [US3] Add struct tags to PostgresConfig fields in postgres_config.go for config package integration (env, default, required tags)
- [ ] T051 [US3] Add struct tags to RedisConfig fields in redis_config.go for config package integration (env, default, required tags)
- [ ] T052 [US3] Implement Validate() method on PostgresConfig in postgres_config.go (check required fields, return descriptive errors listing missing fields)
- [ ] T053 [US3] Implement Validate() method on RedisConfig in redis_config.go (check required fields, return descriptive errors)
- [ ] T054 [US3] Ensure String() methods mask passwords and sensitive tokens in postgres_config.go
- [ ] T055 [US3] Ensure String() methods mask passwords and sensitive tokens in redis_config.go
- [ ] T056 [US3] Document config package integration in pkg/database/doc.go with examples

**Run all User Story 3 tests - must all PASS**

**Checkpoint**: Configuration structs integrate with platform config package, validation works, credentials masked

---

## Phase 6: User Story 4 - Database Helper Functions (Priority: P4)

**Goal**: Provide convenient helper functions for transactions, context-aware queries, and bulk operations to reduce boilerplate

**Independent Test**: Execute transaction with multiple statements, verify rollback on error, confirm context cancellation terminates query

### Tests for User Story 4 (TDD - Write FIRST, Ensure FAIL)

- [ ] T057 [P] [US4] Write integration tests for transaction helpers in tests/database/postgres_tx_test.go (test BEGIN, COMMIT, ROLLBACK, nested transactions)
- [ ] T058 [P] [US4] Write integration tests for transaction error handling in tests/database/postgres_tx_test.go (test rollback on error)
- [ ] T059 [P] [US4] Write integration tests for context-aware query execution in tests/database/helpers_test.go (test context cancellation)
- [ ] T060 [P] [US4] Write integration tests for bulk insert helper in tests/database/helpers_test.go (test batch insert performance)
- [ ] T061 [P] [US4] Write unit tests for query parameter binding in tests/database/helpers_test.go (verify SQL injection prevention)
- [ ] T062 [P] [US4] Write unit tests for error context in tests/database/helpers_test.go (verify errors include query context without exposing sensitive data)

**Verify all tests FAIL before proceeding to implementation**

### Implementation for User Story 4

- [ ] T063 [P] [US4] Create pkg/database/postgres_tx.go with WithTransaction helper function (takes context, *pgxpool.Pool, transaction func, returns error)
- [ ] T064 [US4] Implement transaction lifecycle management in postgres_tx.go (BEGIN, defer ROLLBACK, COMMIT on success)
- [ ] T065 [US4] Add transaction error wrapping with context in postgres_tx.go
- [ ] T066 [P] [US4] Create pkg/database/postgres_helpers.go with context-aware query execution helpers (QueryRow, Query, Exec with context)
- [ ] T067 [US4] Implement bulk insert helper in postgres_helpers.go using pgx.Batch
- [ ] T068 [US4] Add parameter binding helpers in postgres_helpers.go (prevent SQL injection)
- [ ] T069 [US4] Implement error context enrichment in postgres_helpers.go (include query info without sensitive params)
- [ ] T070 [US4] Add query timeout enforcement using context in postgres_helpers.go
- [ ] T071 [P] [US4] Create pkg/database/redis_helpers.go with common Redis operation helpers (SetWithTTL, GetJSON, SetJSON if needed)

**Run all User Story 4 tests - must all PASS**

**Checkpoint**: Helper functions reduce boilerplate, transactions work correctly, context cancellation respected

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Documentation, examples, comprehensive testing, and final validation

- [ ] T072 [P] Create pkg/database/README.md with comprehensive usage documentation (quick start, configuration examples, health checks, transactions)
- [ ] T073 [P] Create examples/database-demo/main.go demonstrating PostgreSQL and Redis usage with config package integration
- [ ] T074 [P] Create examples/database-demo/README.md with example documentation and setup instructions
- [ ] T075 [P] Update pkg/database/doc.go with complete package documentation including all public APIs
- [ ] T076 Run go test -race ./tests/database/... to check for race conditions
- [ ] T077 Run go test -cover ./pkg/database/... and verify ≥80% code coverage (Constitution requirement)
- [ ] T078 Run go test -bench=. ./tests/database/... to establish performance baselines
- [ ] T079 [P] Add benchmarks for critical operations in tests/database/postgres_benchmark_test.go (connection creation, query execution, transaction)
- [ ] T080 [P] Add benchmarks for Redis operations in tests/database/redis_benchmark_test.go (SET, GET, TTL operations)
- [ ] T081 Review all error messages for descriptive context and credential masking
- [ ] T082 Run examples/database-demo/main.go to validate quickstart works end-to-end
- [ ] T083 Run go vet ./pkg/database/... for code quality issues
- [ ] T084 Run golangci-lint (if configured) for additional linting
- [ ] T085 Review code against Constitution Principle II (maintainability): function length <50 lines, cyclomatic complexity <10
- [ ] T086 Final code review checklist: modularity, test coverage, documentation, error handling, performance

**Checkpoint**: Package complete, documented, tested, and ready for production use

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phases 3-6)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed) OR
  - Sequentially in priority order: US1 (P1) → US2 (P2) → US3 (P3) → US4 (P4)
- **Polish (Phase 7)**: Depends on all user stories being complete

### User Story Dependencies

- **User Story 1 (P1 - PostgreSQL)**: Can start after Foundational - No dependencies on other stories
- **User Story 2 (P2 - Redis)**: Can start after Foundational - No dependencies on other stories (parallel with US1)
- **User Story 3 (P3 - Configuration)**: Can start after Foundational - Enhances US1 and US2 but they're independently functional
- **User Story 4 (P4 - Helpers)**: Can start after Foundational - Builds on US1 (PostgreSQL) for transaction helpers

### Within Each User Story (TDD Workflow)

1. **Tests FIRST** (marked with TDD note) - Write all tests for the user story
2. **Verify FAIL** - Run tests, confirm they fail (proving they test real behavior)
3. **Implementation** - Write minimal code to make tests pass
4. **Verify PASS** - Run tests, confirm all pass
5. **Refactor** - Improve code while keeping tests green
6. **Checkpoint** - Story complete and independently testable

### Parallel Opportunities

- **Phase 1 (Setup)**: T001-T006 can all run in parallel (different directories)
- **Phase 2 (Foundational)**: T008, T010 can run in parallel (different test files)
- **Phase 3 (US1 Tests)**: T013-T017 can all run in parallel (different test files)
- **Phase 3 (US1 Impl)**: T018-T019 can run in parallel (config files), then T024-T028 depend on T020-T023
- **Phase 4 (US2 Tests)**: T029-T034 can all run in parallel (different test files)
- **Phase 4 (US2 Impl)**: T035-T036 can run in parallel (config files)
- **Phase 5 (US3 Tests)**: T045-T049 can all run in parallel (different test aspects)
- **Phase 6 (US4 Tests)**: T057-T062 can all run in parallel (different test files)
- **Phase 6 (US4 Impl)**: T063-T065 (tx), T066-T070 (helpers), T071 (redis) are in different files
- **Phase 7 (Polish)**: T072-T075 (docs), T079-T080 (benchmarks) can run in parallel
- **Entire User Stories**: US1 and US2 can be developed in parallel by different team members after Phase 2

---

## Implementation Strategy

### MVP First (Minimum Viable Package)

**Deliver PostgreSQL connection management first:**

1. Complete Phase 1: Setup (6 tasks)
2. Complete Phase 2: Foundational (6 tasks)
3. Complete Phase 3: User Story 1 - PostgreSQL (16 tasks)
4. **STOP and VALIDATE**: Test PostgreSQL independently with example
5. **MVP READY**: Applications can now use PostgreSQL connections

### Incremental Delivery

**Add features progressively:**

1. Setup + Foundational → Foundation ready (12 tasks)
2. Add User Story 1 (PostgreSQL) → Test → **MVP Release** (28 total tasks)
3. Add User Story 2 (Redis) → Test → **v0.2 Release** (44 total tasks)
4. Add User Story 3 (Config Integration) → Test → **v0.3 Release** (54 total tasks)
5. Add User Story 4 (Helpers) → Test → **v0.4 Release** (69 total tasks)
6. Complete Polish → **v1.0 Release** (86 total tasks)

Each increment adds value without breaking previous functionality.

### Parallel Team Strategy

**With multiple developers:**

1. **Everyone**: Complete Phase 1 + Phase 2 together (12 tasks)
2. **Split after Foundational complete:**
   - **Developer A**: User Story 1 (PostgreSQL) - 16 tasks
   - **Developer B**: User Story 2 (Redis) - 16 tasks
   - **Developer C**: Prepare User Story 3/4 tests
3. **Integration**: US1 and US2 complete independently, then integrate
4. **Sequential**: US3 (config) then US4 (helpers) as enhancements
5. **Together**: Phase 7 (Polish) - final validation

---

## TDD Checklist (Per User Story)

- [ ] All tests written BEFORE implementation
- [ ] Tests run and FAIL initially (proves they test behavior)
- [ ] Implementation written to make tests pass
- [ ] Tests run and PASS after implementation
- [ ] Code refactored while keeping tests green
- [ ] Coverage measured and ≥80% threshold met
- [ ] User story independently testable and functional

---

## Notes

- **[P] tasks**: Different files, can run in parallel
- **[Story] label**: Maps task to user story (US1, US2, US3, US4)
- **TDD MANDATORY**: Tests before implementation (Constitution Principle III)
- **Coverage**: Must achieve ≥80% (Constitution Principle IV)
- **Independent Stories**: Each user story delivers value standalone
- **Test Failure**: If tests don't fail initially, they don't test anything
- **Checkpoints**: Stop after each user story to validate independently
- **Commit Strategy**: Commit tests separately, then implementation, then refactoring
