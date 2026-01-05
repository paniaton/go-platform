# Tasks: Chi App Builder

**Input**: Design documents from `/specs/002-chi-app-builder/`
**Prerequisites**: plan.md, spec.md, data-model.md, contracts/public-api.md, research.md, quickstart.md

**Tests**: This feature follows TDD methodology per Constitution principle III. All test tasks are included and MUST be written FIRST before implementation tasks.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

This is a Go library package extending existing core packages:
- Implementation files: `pkg/server/`
- Test files: `pkg/server/*_test.go`
- Examples: `examples/chi-app/`
- Documentation: `docs/`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and dependency setup

- [X] T001 Add Chi router v5+ dependency to go.mod via `go get github.com/go-chi/chi/v5`
- [X] T002 [P] Create pkg/server/app.go with Application and dependency structs (unexported fields only)
- [X] T003 [P] Create pkg/server/middleware.go for built-in middleware implementations
- [X] T004 [P] Create examples/chi-app/ directory structure with main.go and config.yaml

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core types and validation infrastructure that ALL user stories depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T005 Define Config struct in pkg/server/app.go with all fields from data-model.md (Port, ReadTimeout, WriteTimeout, ShutdownTimeout, EnableCORS, EnableRecovery, EnableLogging, EnableTracing)
- [X] T006 [P] Define AppOption type as `func(*Application) error` in pkg/server/app.go
- [X] T007 [P] Define Router interface in pkg/server/app.go with HTTP method functions
- [X] T008 [P] Define error types (ValidationError, RouteConflictError, DependencyError) in pkg/server/app.go
- [X] T009 Implement configuration defaults as constants in pkg/server/app.go (DefaultPort, DefaultReadTimeout, DefaultWriteTimeout, DefaultShutdownTimeout)

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Application Initialization (Priority: P1) 🎯 MVP

**Goal**: Developers can create a new application with HTTP router, configuration, logging, and server in a single call with sensible defaults

**Independent Test**: Create application with defaults, verify all components initialized, start server, send health check request, verify response, shutdown gracefully

### Tests for User Story 1 ⚠️

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [X] T010 [P] [US1] Write test for NewApplication with default options in pkg/server/app_test.go
- [X] T011 [P] [US1] Write test for NewApplication with custom port in pkg/server/app_test.go
- [X] T012 [P] [US1] Write test for NewApplication with custom logger in pkg/server/app_test.go
- [X] T013 [P] [US1] Write test for NewApplication with custom timeouts in pkg/server/app_test.go
- [X] T014 [P] [US1] Write test for NewApplication with invalid configuration in pkg/server/app_test.go
- [X] T015 [P] [US1] Write test for Application.Config() getter in pkg/server/app_test.go
- [X] T016 [P] [US1] Write test for Application.Logger() getter in pkg/server/app_test.go

### Implementation for User Story 1

- [X] T017 [US1] Implement NewApplication function in pkg/server/app.go (functional options pattern, create Application with defaults)
- [X] T018 [P] [US1] Implement WithPort option function in pkg/server/app.go
- [X] T019 [P] [US1] Implement WithLogger option function in pkg/server/app.go
- [X] T020 [P] [US1] Implement WithTimeouts option function in pkg/server/app.go
- [X] T021 [P] [US1] Implement WithRecovery option function in pkg/server/app.go
- [X] T022 [P] [US1] Implement WithLogging option function in pkg/server/app.go
- [X] T023 [P] [US1] Implement WithTracing option function in pkg/server/app.go
- [X] T024 [US1] Implement configuration validation in NewApplication (port format, positive timeouts) in pkg/server/app.go
- [X] T025 [P] [US1] Implement Application.Config() getter method in pkg/server/app.go
- [X] T026 [P] [US1] Implement Application.Logger() getter method in pkg/server/app.go
- [X] T027 [US1] Initialize Chi router in NewApplication and wrap as http.Handler in pkg/server/app.go
- [X] T028 [US1] Verify all acceptance scenarios pass for User Story 1

**Checkpoint**: At this point, User Story 1 should be fully functional - applications can be created with validated configuration

---

## Phase 4: User Story 2 - Route Registration (Priority: P2)

**Goal**: Developers can register HTTP routes with various methods, create route groups, and detect conflicts at registration time

**Independent Test**: Register multiple routes with different methods, verify handlers execute with context, test route groups with middleware, attempt duplicate registration and verify error

### Tests for User Story 2 ⚠️

- [X] T029 [P] [US2] Write test for Application.Get() route registration in pkg/server/app_test.go
- [X] T030 [P] [US2] Write test for Application.Post() route registration in pkg/server/app_test.go
- [X] T031 [P] [US2] Write test for Application.Put/Delete/Patch/Options() in pkg/server/app_test.go
- [X] T032 [P] [US2] Write test for Application.Group() with shared prefix in pkg/server/app_test.go
- [X] T033 [P] [US2] Write test for duplicate route detection (RouteConflictError) in pkg/server/app_test.go
- [X] T034 [P] [US2] Write test for route registration after Start() returns error in pkg/server/app_test.go
- [X] T035 [P] [US2] Write test for invalid route pattern in pkg/server/app_test.go

### Implementation for User Story 2

- [X] T036 [P] [US2] Define route struct in pkg/server/app.go (unexported: method, pattern, handler, middleware)
- [X] T037 [P] [US2] Add routes registry to Application struct in pkg/server/app.go
- [X] T038 [US2] Implement Application.Get() method in pkg/server/app.go (register route, check for duplicates, check started flag)
- [X] T039 [P] [US2] Implement Application.Post() method in pkg/server/app.go
- [X] T040 [P] [US2] Implement Application.Put() method in pkg/server/app.go
- [X] T041 [P] [US2] Implement Application.Delete() method in pkg/server/app.go
- [X] T042 [P] [US2] Implement Application.Patch() method in pkg/server/app.go
- [X] T043 [P] [US2] Implement Application.Options() method in pkg/server/app.go
- [X] T044 [US2] Implement route conflict detection logic in pkg/server/app.go (check method+pattern uniqueness)
- [X] T045 [US2] Implement Application.Group() method in pkg/server/app.go (create Chi subrouter with prefix)
- [X] T046 [US2] Implement started flag check in all route registration methods in pkg/server/app.go
- [X] T047 [US2] Implement RouteConflictError with Error() method in pkg/server/app.go
- [X] T048 [US2] Verify all acceptance scenarios pass for User Story 2

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently - routes can be registered and organized

---

## Phase 5: User Story 3 - Middleware Integration (Priority: P3)

**Goal**: Developers have pre-built middleware (logging, recovery, CORS, tracing) that integrates with core logger package

**Independent Test**: Enable each middleware, make requests that trigger middleware logic, verify logs contain expected data, test panic recovery, test CORS preflight

### Tests for User Story 3 ⚠️

- [X] T049 [P] [US3] Write test for logging middleware in pkg/server/middleware_test.go
- [X] T050 [P] [US3] Write test for recovery middleware (panic handling) in pkg/server/middleware_test.go
- [X] T051 [P] [US3] Write test for CORS middleware with preflight OPTIONS in pkg/server/middleware_test.go
- [X] T052 [P] [US3] Write test for WithCORS option in pkg/server/app_test.go
- [X] T053 [P] [US3] Write test for WithCORSConfig option in pkg/server/app_test.go
- [X] T054 [P] [US3] Write test for request tracing middleware (correlation ID) in pkg/server/middleware_test.go
- [X] T055 [P] [US3] Write test for middleware execution order in pkg/server/middleware_test.go

### Implementation for User Story 3

- [X] T056 [P] [US3] Implement loggingMiddleware function in pkg/server/middleware.go (log method, path, status, duration, correlation ID)
- [X] T057 [P] [US3] Implement recoveryMiddleware function in pkg/server/middleware.go (recover panic, log with stack trace, return 500)
- [X] T058 [P] [US3] Implement corsMiddleware function in pkg/server/middleware.go (handle preflight, set CORS headers)
- [X] T059 [P] [US3] Implement tracingMiddleware function in pkg/server/middleware.go (generate correlation ID, add to context)
- [X] T060 [US3] Implement WithCORS option function in pkg/server/app.go (enable CORS with defaults)
- [X] T061 [US3] Implement WithCORSConfig option function in pkg/server/app.go (custom origins, methods, headers)
- [X] T062 [US3] Apply enabled middleware to Chi router in NewApplication in pkg/server/app.go (order: tracing → logging → recovery)
- [X] T063 [US3] Add middleware configuration fields to Config struct in pkg/server/app.go
- [X] T064 [US3] Verify all acceptance scenarios pass for User Story 3

**Checkpoint**: At this point, User Stories 1, 2, AND 3 should all work independently - middleware enhances all routes

---

## Phase 6: User Story 4 - Application Lifecycle Management (Priority: P4)

**Goal**: Developers can start, stop, and gracefully shutdown applications with signal handling and resource cleanup

**Independent Test**: Start application, verify server listening, send shutdown signal, verify in-flight requests complete, verify new requests rejected during shutdown

### Tests for User Story 4 ⚠️

- [X] T065 [P] [US4] Write test for Application.Start() success in pkg/server/app_test.go
- [X] T066 [P] [US4] Write test for Application.Start() with port already in use in pkg/server/app_test.go
- [X] T067 [P] [US4] Write test for Application.Start() called twice returns error in pkg/server/app_test.go
- [X] T068 [P] [US4] Write test for Application.Shutdown() with graceful completion in pkg/server/app_test.go
- [X] T069 [P] [US4] Write test for Application.Shutdown() with timeout in pkg/server/app_test.go
- [X] T070 [P] [US4] Write test for Application.Shutdown() called before Start() returns error in pkg/server/app_test.go
- [X] T071 [P] [US4] Write integration test for full lifecycle (start → requests → shutdown) in pkg/server/app_test.go

### Implementation for User Story 4

- [X] T072 [US4] Implement Application.Start() method in pkg/server/app.go (set started flag, lock routes/deps, start HTTP server)
- [X] T073 [US4] Implement Application.Shutdown() method in pkg/server/app.go (stop accepting requests, wait for in-flight, cleanup)
- [X] T074 [US4] Add started flag and mutex to Application struct in pkg/server/app.go
- [X] T075 [US4] Implement started flag check in Start() to prevent double-start in pkg/server/app.go
- [X] T076 [US4] Log lifecycle events (startup, shutdown initiated, shutdown complete) in pkg/server/app.go
- [X] T077 [US4] Integrate with existing Server from pkg/server/server.go for HTTP listening
- [X] T078 [US4] Handle context timeout in Shutdown() method in pkg/server/app.go
- [X] T079 [US4] Verify all acceptance scenarios pass for User Story 4

**Checkpoint**: At this point, User Stories 1-4 should all work - complete lifecycle management is functional

---

## Phase 7: User Story 5 - Dependency Injection (Priority: P5)

**Goal**: Developers can register custom dependencies (database, cache, services) and access them from handlers with lifecycle management

**Independent Test**: Register multiple dependencies with initialization order, access from handler, verify cleanup on shutdown, test initialization failure halts startup

### Tests for User Story 5 ⚠️

- [X] T080 [P] [US5] Write test for Application.RegisterDependency() before Start() in pkg/server/app_test.go
- [X] T081 [P] [US5] Write test for Application.RegisterDependency() after Start() returns error in pkg/server/app_test.go
- [X] T082 [P] [US5] Write test for Application.GetDependency() returns initialized dependency in pkg/server/app_test.go
- [X] T083 [P] [US5] Write test for Application.GetDependency() with not found error in pkg/server/app_test.go
- [X] T084 [P] [US5] Write test for dependency initialization order in pkg/server/app_test.go
- [X] T085 [P] [US5] Write test for dependency cleanup in reverse order in pkg/server/app_test.go
- [X] T086 [P] [US5] Write test for dependency initialization failure halts startup in pkg/server/app_test.go
- [X] T087 [P] [US5] Write test for duplicate dependency name returns error in pkg/server/app_test.go

### Implementation for User Story 5

- [X] T088 [P] [US5] Define dependency struct in pkg/server/app.go (name, instance, init, cleanup, order)
- [X] T089 [P] [US5] Add dependencies map and mutex to Application struct in pkg/server/app.go
- [X] T090 [US5] Implement Application.RegisterDependency() method in pkg/server/app.go (check started flag, check uniqueness, add to map)
- [X] T091 [US5] Implement Application.GetDependency() method in pkg/server/app.go (check initialization, return instance)
- [X] T092 [US5] Implement dependency initialization in Start() method in pkg/server/app.go (call init() in order, halt on error)
- [X] T093 [US5] Implement dependency cleanup in Shutdown() method in pkg/server/app.go (call cleanup() in reverse order)
- [X] T094 [US5] Implement DependencyError type with Error() method in pkg/server/app.go
- [X] T095 [US5] Add dependency locking check in RegisterDependency() in pkg/server/app.go
- [X] T096 [US5] Verify all acceptance scenarios pass for User Story 5

**Checkpoint**: All user stories (1-5) should now be independently functional - complete app builder is ready

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories, examples, and documentation

- [X] T097 [P] Create minimal example in examples/chi-app/main.go demonstrating basic application (User Story 1)
- [X] T098 [P] Create advanced example in examples/chi-app/advanced.go demonstrating all features (all user stories)
- [X] T099 [P] Create example config.yaml in examples/chi-app/ with all configuration options
- [X] T100 [P] Add package documentation to pkg/server/doc.go with overview and examples
- [X] T101 [P] Update pkg/server/README.md with application builder usage guide
- [X] T102 [P] Create docs/app-builder.md comprehensive guide
- [X] T103 [P] Add godoc comments to all exported types and functions in pkg/server/app.go
- [X] T104 [P] Add godoc comments to all middleware functions in pkg/server/middleware.go
- [X] T105 Write performance benchmark for application initialization in pkg/server/app_test.go (target: <500ms)
- [X] T106 [P] Write performance benchmark for request handling in pkg/server/app_test.go (target: 1000+ req/s, p95 <15ms)
- [X] T107 [P] Write performance benchmark for middleware overhead in pkg/server/middleware_test.go (target: <2ms)
- [X] T108 Run quickstart.md validation - verify all examples work as documented
- [X] T109 Verify 80%+ test coverage across pkg/server/app.go and pkg/server/middleware.go
- [X] T110 Run golangci-lint and fix any issues in pkg/server/

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3-7)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3 → P4 → P5)
- **Polish (Phase 8)**: Depends on all user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - Depends on US1 (Application initialization)
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) - Depends on US1 and US2 (Application and routes exist)
- **User Story 4 (P4)**: Can start after Foundational (Phase 2) - Depends on US1, US2, US3 (complete application with routes and middleware)
- **User Story 5 (P5)**: Can start after Foundational (Phase 2) - Depends on US1, US4 (Application initialization and lifecycle)

### Within Each User Story

- Tests MUST be written and FAIL before implementation (TDD Red-Green-Refactor)
- Option functions before main Application methods
- Core implementation before integration
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel (T002, T003, T004)
- All Foundational tasks marked [P] can run in parallel (T006, T007, T008)
- All tests for a user story marked [P] can run in parallel (write multiple test functions simultaneously)
- All option functions within a story marked [P] can run in parallel (different files or different functions)
- Different user stories CAN be worked on in parallel if dependencies are met (e.g., US3 and US5 can both start after US1, US2, US4)

---

## Parallel Example: User Story 1

```bash
# Launch all tests for User Story 1 together:
Task: "Write test for NewApplication with default options in pkg/server/app_test.go"
Task: "Write test for NewApplication with custom port in pkg/server/app_test.go"
Task: "Write test for NewApplication with custom logger in pkg/server/app_test.go"
Task: "Write test for NewApplication with custom timeouts in pkg/server/app_test.go"
Task: "Write test for NewApplication with invalid configuration in pkg/server/app_test.go"
Task: "Write test for Application.Config() getter in pkg/server/app_test.go"
Task: "Write test for Application.Logger() getter in pkg/server/app_test.go"

# Launch all option functions for User Story 1 together:
Task: "Implement WithPort option function in pkg/server/app.go"
Task: "Implement WithLogger option function in pkg/server/app.go"
Task: "Implement WithTimeouts option function in pkg/server/app.go"
Task: "Implement WithRecovery option function in pkg/server/app.go"
Task: "Implement WithLogging option function in pkg/server/app.go"
Task: "Implement WithTracing option function in pkg/server/app.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: Test User Story 1 independently (can create and configure applications)
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP: basic application creation)
3. Add User Story 2 → Test independently → Deploy/Demo (can now register routes)
4. Add User Story 3 → Test independently → Deploy/Demo (middleware enhances all routes)
5. Add User Story 4 → Test independently → Deploy/Demo (lifecycle management complete)
6. Add User Story 5 → Test independently → Deploy/Demo (full dependency injection support)
7. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (blocking others)
   - Wait for US1 completion
   - Developer A: User Story 2, Developer B: User Story 5 (parallel)
   - Wait for US2 completion
   - Developer A: User Story 3, Developer C: User Story 4 (parallel)
3. Stories complete and integrate independently

---

## Notes

- [P] tasks = different files/functions, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- TDD REQUIRED: Verify tests fail (RED) before implementing (GREEN), then refactor
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Target 80%+ test coverage per Constitution IV
- All error messages must be descriptive with context per FR-004, FR-009, FR-024
- Function length <50 lines, cyclomatic complexity <10 per Constitution II
