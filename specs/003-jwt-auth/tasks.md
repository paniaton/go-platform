# Tasks: JWT Authentication & Password Management

**Input**: Design documents from `/specs/003-jwt-auth/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/public-api.md, quickstart.md

**Tests**: Following TDD principles per constitution - tests MUST be written before implementation and MUST fail initially.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3, US4)
- Include exact file paths in descriptions

## Path Conventions

- Library package: `pkg/auth/` (authentication primitives)
- Integration tests: `tests/auth/` (full authentication flow tests)
- Example application: `examples/auth-demo/` (demonstration of auth package usage)

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic package structure

- [X] T001 Create pkg/auth/ directory structure for authentication package
- [X] T002 [P] Add golang-jwt/jwt v5 dependency to go.mod
- [X] T003 [P] Add golang.org/x/crypto/bcrypt dependency to go.mod
- [X] T004 Create pkg/auth/doc.go with package documentation and usage examples
- [X] T005 Create pkg/auth/errors.go with all authentication error variables (ErrPasswordTooShort, ErrInvalidPassword, ErrExpiredToken, etc.)
- [X] T006 Run go mod tidy to ensure all dependencies are properly resolved

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core data structures that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T007 Create pkg/auth/claims.go with Claims struct definition (Sub, Iat, Exp, Jti, Email, Roles, Permissions, Custom fields)
- [X] T008 Create pkg/auth/claims_test.go with test fixtures for Claims struct
- [X] T009 Implement context key pattern in pkg/auth/claims.go (unexported contextKey type and claimsKey variable)
- [X] T010 Create tests/auth/ directory for integration tests
- [X] T011 Create tests/auth/fixtures/ directory for test data (test secrets, sample tokens)

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Secure Password Storage and Validation (Priority: P1) 🎯 MVP

**Goal**: Provide secure bcrypt-based password hashing and validation with strength requirements

**Independent Test**: Register a test user with password, verify hash is stored (not plaintext), validate with correct/incorrect passwords, test weak password rejection

### Tests for User Story 1 (TDD - Red Phase)

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [X] T012 [P] [US1] Write unit test for HashPassword in pkg/auth/password_test.go: test successful hashing returns non-empty hash
- [X] T013 [P] [US1] Write unit test for HashPassword in pkg/auth/password_test.go: test password >72 bytes returns ErrPasswordTooLong
- [X] T014 [P] [US1] Write unit test for HashPassword in pkg/auth/password_test.go: test same password hashed twice produces different hashes (unique salts)
- [X] T015 [P] [US1] Write unit test for ValidatePassword in pkg/auth/password_test.go: test correct password validates successfully
- [X] T016 [P] [US1] Write unit test for ValidatePassword in pkg/auth/password_test.go: test incorrect password returns ErrInvalidPassword
- [X] T017 [P] [US1] Write unit test for ValidatePassword in pkg/auth/password_test.go: test invalid hash format returns ErrInvalidHash
- [X] T018 [P] [US1] Write unit test for ValidatePasswordStrength in pkg/auth/password_test.go: test password <8 chars returns ErrPasswordTooShort
- [X] T019 [P] [US1] Write unit test for ValidatePasswordStrength in pkg/auth/password_test.go: test password missing uppercase returns ErrPasswordMissingUppercase
- [X] T020 [P] [US1] Write unit test for ValidatePasswordStrength in pkg/auth/password_test.go: test password missing lowercase returns ErrPasswordMissingLowercase
- [X] T021 [P] [US1] Write unit test for ValidatePasswordStrength in pkg/auth/password_test.go: test password missing number returns ErrPasswordMissingNumber
- [X] T022 [P] [US1] Write unit test for ValidatePasswordStrength in pkg/auth/password_test.go: test password missing special char returns ErrPasswordMissingSpecial
- [X] T023 [P] [US1] Write unit test for ValidatePasswordStrength in pkg/auth/password_test.go: test valid strong password returns nil error
- [X] T024 [US1] Run tests to verify they FAIL (Red phase) - go test ./pkg/auth -v -run Password

### Implementation for User Story 1 (TDD - Green Phase)

- [X] T025 [US1] Implement HashPassword function in pkg/auth/password.go with bcrypt cost factor 12 (FR-001)
- [X] T026 [US1] Implement ValidatePassword function in pkg/auth/password.go using bcrypt.CompareHashAndPassword with constant-time comparison (FR-013)
- [X] T027 [US1] Implement ValidatePasswordStrength function in pkg/auth/password.go enforcing 8+ chars, uppercase, lowercase, number, special char (FR-002)
- [X] T028 [US1] Run tests to verify they PASS (Green phase) - go test ./pkg/auth -v -run Password
- [X] T029 [US1] Add godoc comments to all exported password functions

### Benchmarks for User Story 1

- [X] T030 [P] [US1] Write benchmark for HashPassword in pkg/auth/password_test.go (target: <200ms at p95, SC-002)
- [X] T031 [P] [US1] Write benchmark for ValidatePassword in pkg/auth/password_test.go
- [X] T032 [US1] Run benchmarks and verify performance targets - go test -bench=Password -benchmem ./pkg/auth

**Checkpoint**: At this point, User Story 1 should be fully functional - password hashing and validation works independently

---

## Phase 4: User Story 2 - JWT Token Generation and Signing (Priority: P2)

**Goal**: Generate signed JWT tokens with user claims and configurable expiration

**Independent Test**: Authenticate a test user, verify JWT structure (header.payload.signature), decode payload to check claims, validate signature

### Tests for User Story 2 (TDD - Red Phase)

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T033 [P] [US2] Write unit test for GenerateToken in pkg/auth/jwt_test.go: test successful token generation returns non-empty string
- [ ] T034 [P] [US2] Write unit test for GenerateToken in pkg/auth/jwt_test.go: test generated token has 3 parts separated by dots (header.payload.signature)
- [ ] T035 [P] [US2] Write unit test for GenerateToken in pkg/auth/jwt_test.go: test missing required claims (sub, iat, exp, jti) returns ErrInvalidClaims
- [ ] T036 [P] [US2] Write unit test for GenerateToken in pkg/auth/jwt_test.go: test secret key <32 bytes returns ErrInvalidSecretKey
- [ ] T037 [P] [US2] Write unit test for GenerateToken in pkg/auth/jwt_test.go: test custom claims (email, roles) are included in payload
- [ ] T038 [P] [US2] Write unit test for GenerateToken in pkg/auth/jwt_test.go: test each token has unique jti claim
- [ ] T039 [P] [US2] Write unit test for GenerateRefreshToken in pkg/auth/jwt_test.go: test successful refresh token generation
- [ ] T040 [P] [US2] Write unit test for GenerateRefreshToken in pkg/auth/jwt_test.go: test refresh token contains type="refresh" claim
- [ ] T041 [P] [US2] Write unit test for GenerateRefreshToken in pkg/auth/jwt_test.go: test refresh token has longer expiration than access token
- [ ] T042 [P] [US2] Write unit test for GenerateRefreshToken in pkg/auth/jwt_test.go: test empty userID returns ErrInvalidUserID
- [ ] T043 [US2] Run tests to verify they FAIL (Red phase) - go test ./pkg/auth -v -run Generate

### Implementation for User Story 2 (TDD - Green Phase)

- [ ] T044 [US2] Implement GenerateToken function in pkg/auth/jwt.go using golang-jwt/jwt v5 with HS256 algorithm (FR-004)
- [ ] T045 [US2] Implement token header creation in pkg/auth/jwt.go with alg=HS256, typ=JWT
- [ ] T046 [US2] Implement claims validation in pkg/auth/jwt.go ensuring sub, iat, exp, jti are present (FR-003)
- [ ] T047 [US2] Implement secret key validation in pkg/auth/jwt.go requiring >=32 bytes
- [ ] T048 [US2] Implement GenerateRefreshToken function in pkg/auth/jwt.go with minimal claims (sub, type=refresh, iat, exp, jti)
- [ ] T049 [US2] Set default token expiration times in pkg/auth/jwt.go: access tokens 15min, refresh tokens 7 days (FR-010)
- [ ] T050 [US2] Run tests to verify they PASS (Green phase) - go test ./pkg/auth -v -run Generate
- [ ] T051 [US2] Add godoc comments to all exported JWT generation functions

### Benchmarks for User Story 2

- [ ] T052 [P] [US2] Write benchmark for GenerateToken in pkg/auth/jwt_test.go (target: <500ms end-to-end, SC-001)
- [ ] T053 [P] [US2] Write benchmark for GenerateRefreshToken in pkg/auth/jwt_test.go
- [ ] T054 [US2] Run benchmarks and verify performance targets - go test -bench=Generate -benchmem ./pkg/auth

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently - can hash passwords and generate JWT tokens

---

## Phase 5: User Story 3 - JWT Validation Middleware (Priority: P3)

**Goal**: Provide Chi middleware for automatic JWT validation and claims extraction

**Independent Test**: Protect a test endpoint with middleware, send requests with valid/invalid/expired/missing tokens, verify correct HTTP responses and claims availability

### Tests for User Story 3 (TDD - Red Phase)

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T055 [P] [US3] Write unit test for ValidateToken in pkg/auth/jwt_test.go: test valid token returns claims without error
- [ ] T056 [P] [US3] Write unit test for ValidateToken in pkg/auth/jwt_test.go: test malformed token (wrong structure) returns ErrMalformedToken
- [ ] T057 [P] [US3] Write unit test for ValidateToken in pkg/auth/jwt_test.go: test invalid signature returns ErrInvalidSignature
- [ ] T058 [P] [US3] Write unit test for ValidateToken in pkg/auth/jwt_test.go: test expired token (exp < now) returns ErrExpiredToken
- [ ] T059 [P] [US3] Write unit test for ValidateToken in pkg/auth/jwt_test.go: test token missing required claims returns ErrMissingClaims
- [ ] T060 [P] [US3] Write unit test for ValidateToken in pkg/auth/jwt_test.go: test tampered payload (changed sub claim) returns ErrInvalidSignature
- [ ] T061 [P] [US3] Write unit test for GetClaims in pkg/auth/claims_test.go: test retrieves claims from context successfully
- [ ] T062 [P] [US3] Write unit test for GetClaims in pkg/auth/claims_test.go: test returns ErrClaimsNotFound when context has no claims
- [ ] T063 [P] [US3] Write integration test for JWTMiddleware in tests/auth/integration_test.go: test request with valid token proceeds to handler
- [ ] T064 [P] [US3] Write integration test for JWTMiddleware in tests/auth/integration_test.go: test request without Authorization header returns 401 with "missing authorization token"
- [ ] T065 [P] [US3] Write integration test for JWTMiddleware in tests/auth/integration_test.go: test request with expired token returns 401 with "token has expired"
- [ ] T066 [P] [US3] Write integration test for JWTMiddleware in tests/auth/integration_test.go: test request with invalid signature returns 401 with "invalid token signature"
- [ ] T067 [P] [US3] Write integration test for JWTMiddleware in tests/auth/integration_test.go: test request with malformed token returns 401 with "invalid token signature" (FR-009, clarification Q4)
- [ ] T068 [P] [US3] Write integration test for JWTMiddleware in tests/auth/integration_test.go: test claims available in handler via GetClaims(ctx)
- [ ] T069 [P] [US3] Write integration test for JWTMiddleware in tests/auth/integration_test.go: test middleware applies to route groups (multiple routes protected)
- [ ] T070 [US3] Run tests to verify they FAIL (Red phase) - go test ./pkg/auth ./tests/auth -v -run Validate -run GetClaims -run JWTMiddleware

### Implementation for User Story 3 (TDD - Green Phase)

- [ ] T071 [US3] Implement ValidateToken function in pkg/auth/jwt.go with signature verification (FR-005)
- [ ] T072 [US3] Implement expiration check in pkg/auth/jwt.go comparing exp claim with current time (FR-006)
- [ ] T073 [US3] Implement required claims validation in pkg/auth/jwt.go (sub, iat, exp, jti must be present, FR-003)
- [ ] T074 [US3] Implement malformed token handling in pkg/auth/jwt.go (treat as invalid signature, clarification Q4, Q5)
- [ ] T075 [US3] Implement GetClaims function in pkg/auth/claims.go with type-safe context retrieval
- [ ] T076 [US3] Implement SetClaims helper function in pkg/auth/claims.go to store claims in context (unexported, used by middleware)
- [ ] T077 [US3] Implement JWTMiddleware function in pkg/auth/middleware.go extracting token from Authorization header with Bearer scheme (FR-007)
- [ ] T078 [US3] Implement middleware token validation in pkg/auth/middleware.go calling ValidateToken
- [ ] T079 [US3] Implement middleware error responses in pkg/auth/middleware.go: HTTP 401 with plain text body (FR-009, clarification Q2)
- [ ] T080 [US3] Implement middleware claims storage in pkg/auth/middleware.go adding claims to request context (FR-008)
- [ ] T081 [US3] Run tests to verify they PASS (Green phase) - go test ./pkg/auth ./tests/auth -v -run Validate -run GetClaims -run JWTMiddleware
- [ ] T082 [US3] Add godoc comments to all exported middleware and validation functions

### Benchmarks for User Story 3

- [ ] T083 [P] [US3] Write benchmark for ValidateToken in pkg/auth/jwt_test.go (target: <5ms latency, SC-003)
- [ ] T084 [P] [US3] Write benchmark for JWTMiddleware in tests/auth/integration_test.go (measure end-to-end latency overhead)
- [ ] T085 [US3] Run benchmarks and verify performance targets - go test -bench=Validate -benchmem ./pkg/auth ./tests/auth

**Checkpoint**: At this point, User Stories 1, 2, AND 3 should all work independently - full authentication flow with protected routes functional

---

## Phase 6: User Story 4 - Token Refresh and Expiration Management (Priority: P4)

**Goal**: Enable token refresh mechanism for extended sessions without re-authentication

**Independent Test**: Generate access and refresh tokens, wait until access token expires, use refresh token to obtain new access token, verify old token becomes invalid naturally

### Tests for User Story 4 (TDD - Red Phase)

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T086 [P] [US4] Write integration test for token refresh in tests/auth/integration_test.go: test refresh token can be used to generate new access token
- [ ] T087 [P] [US4] Write integration test for token refresh in tests/auth/integration_test.go: test expired refresh token cannot generate new access token
- [ ] T088 [P] [US4] Write integration test for token refresh in tests/auth/integration_test.go: test refresh token has type="refresh" claim that distinguishes it from access tokens
- [ ] T089 [P] [US4] Write integration test for token refresh in tests/auth/integration_test.go: test new access token has fresh expiration time
- [ ] T090 [P] [US4] Write integration test for token refresh in tests/auth/integration_test.go: test refresh tokens have longer expiration than access tokens (7 days vs 15 min)
- [ ] T091 [P] [US4] Write integration test for token refresh in tests/auth/integration_test.go: test old access token expires naturally after refresh (stateless, FR-016, clarification Q1)
- [ ] T092 [US4] Run tests to verify they FAIL (Red phase) - go test ./tests/auth -v -run Refresh

### Implementation for User Story 4 (TDD - Green Phase)

- [ ] T093 [US4] Verify GenerateRefreshToken implementation in pkg/auth/jwt.go sets type="refresh" claim
- [ ] T094 [US4] Verify ValidateToken implementation in pkg/auth/jwt.go can validate both access and refresh tokens
- [ ] T095 [US4] Add helper function IsRefreshToken in pkg/auth/jwt.go to check token type claim
- [ ] T096 [US4] Run tests to verify they PASS (Green phase) - go test ./tests/auth -v -run Refresh
- [ ] T097 [US4] Add godoc comments explaining token refresh flow and stateless design (no active invalidation)

### Documentation for User Story 4

- [ ] T098 [US4] Add token refresh example to pkg/auth/README.md showing refresh endpoint implementation
- [ ] T099 [US4] Document stateless design in pkg/auth/README.md explaining reliance on natural expiration (FR-016, clarification Q1)

**Checkpoint**: All user stories should now be independently functional - complete authentication system with refresh capability

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Documentation, examples, and validation across all user stories

### Package Documentation

- [X] T1& [P] Create pkg/auth/README.md with package overview, installation instructions, and basic usage examples
- [X] T1& [P] Add authentication flow example to pkg/auth/README.md showing registration and login handlers
- [X] T1& [P] Add middleware usage example to pkg/auth/README.md showing route protection with Chi router
- [X] T1& [P] Add token refresh example to pkg/auth/README.md showing refresh endpoint implementation
- [X] T1& [P] Add role-based authorization example to pkg/auth/README.md using claims.Roles field
- [X] T1& [P] Document security best practices in pkg/auth/README.md (HTTPS, secret key storage, password requirements)

### Example Application

- [X] T1& Create examples/auth-demo/ directory for demonstration application
- [X] T1& Create examples/auth-demo/main.go implementing complete auth flow (register, login, protected routes, refresh)
- [X] T1& Create examples/auth-demo/config.yaml with example auth configuration (token TTLs, bcrypt cost)
- [X] T1& Create examples/auth-demo/README.md with instructions to run demo and test endpoints
- [X] T1& Add in-memory user storage to examples/auth-demo/main.go for demonstration (using sync.Map)
- [X] T1& Add example protected route handlers to examples/auth-demo/main.go (profile, admin-only)

### Integration Testing

- [X] T1& [P] Write comprehensive integration test in tests/auth/integration_test.go covering full registration flow (hash password, store user)
- [X] T1& [P] Write comprehensive integration test in tests/auth/integration_test.go covering full login flow (validate password, generate token)
- [X] T1& [P] Write comprehensive integration test in tests/auth/integration_test.go covering protected route access with valid token
- [X] T1& [P] Write comprehensive integration test in tests/auth/integration_test.go covering token refresh flow (use refresh token, get new access token)
- [X] T1& Write load test in tests/auth/integration_test.go verifying 1000+ concurrent auth requests (SC-009)

### Performance Validation

- [X] T1& Run all benchmarks and verify performance criteria met: go test -bench=. -benchmem ./pkg/auth ./tests/auth
- [X] T1& Verify password hashing <200ms at p95 (SC-002)
- [X] T1& Verify JWT validation <5ms latency (SC-003)
- [X] T1& Verify token generation <500ms end-to-end (SC-001)
- [X] T1& Profile middleware for memory allocations and optimize if needed

### Code Quality

- [X] T1& Run golangci-lint on pkg/auth/ and fix any issues: golangci-lint run ./pkg/auth/...
- [X] T1& Verify test coverage meets 80%+ threshold: go test -cover ./pkg/auth
- [X] T1& Verify all exported functions have godoc comments: go doc -all github.com/yourorg/go-platform/pkg/auth
- [X] T1& Review all functions to ensure <50 lines per function (constitutional requirement)
- [X] T1& Review error messages to ensure no sensitive data leaked (passwords, tokens not in logs)
- [X] T1& Verify constant-time comparison used for password validation (timing attack prevention, FR-013)

### Quickstart Validation

- [X] T1& Follow quickstart.md step-by-step to verify accuracy and completeness
- [X] T1& Test all code examples in quickstart.md compile and run correctly
- [X] T1& Verify curl commands in quickstart.md produce expected responses

### Security Review

- [X] T1& Review password hashing implementation for proper bcrypt usage (cost factor 12, unique salts)
- [X] T1& Review JWT signing to ensure HS256 with adequate secret key length (>=32 bytes)
- [X] T1& Review middleware to ensure fail-closed behavior (reject on any error)
- [X] T1& Review error responses to prevent information leakage (same error for malformed/invalid tokens)
- [X] T1& Review context key pattern to ensure unexported type (prevents collisions, clarification Q3)
- [X] T1& Verify no plain-text passwords in logs, error messages, or responses

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3-6)**: All depend on Foundational phase completion
  - User Story 1 (P1) can start after Foundational - no dependencies on other stories
  - User Story 2 (P2) can start after Foundational - functionally independent but typically tested with US1 passwords
  - User Story 3 (P3) can start after Foundational - needs US2 tokens to test middleware
  - User Story 4 (P4) can start after Foundational - needs US2 token generation for refresh implementation
- **Polish (Phase 7)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - Fully independent, provides password primitives
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - Independent implementation, but integration tests may use US1 passwords
- **User Story 3 (P3)**: Should start after User Story 2 (P2) - Needs JWT tokens to validate
- **User Story 4 (P4)**: Should start after User Story 2 (P2) - Needs JWT generation for refresh tokens

### Within Each User Story

- Tests (TDD Red phase) MUST be written and FAIL before implementation
- Implementation (TDD Green phase) makes tests pass
- Benchmarks after implementation passes
- All tasks within a user story must complete before story is considered done
- Story complete before moving to next priority

### Parallel Opportunities

- **Phase 1 Setup**: T002 and T003 (dependency additions) can run in parallel
- **Phase 2 Foundational**: Most tasks are sequential (claims struct needed for tests)
- **User Story 1 Tests**: T012-T023 (all test writing) can run in parallel
- **User Story 1 Benchmarks**: T030-T031 can run in parallel
- **User Story 2 Tests**: T033-T042 (all test writing) can run in parallel
- **User Story 2 Benchmarks**: T052-T053 can run in parallel
- **User Story 3 Tests**: T055-T069 (all test writing) can run in parallel
- **User Story 3 Benchmarks**: T083-T084 can run in parallel
- **User Story 4 Tests**: T086-T091 (all test writing) can run in parallel
- **Phase 7 Documentation**: T100-T105 (README sections) can run in parallel
- **Phase 7 Integration Tests**: T112-T115 can run in parallel

### Critical Path (MVP - User Story 1 Only)

1. T001-T006: Setup (Phase 1)
2. T007-T011: Foundational (Phase 2)
3. T012-T024: User Story 1 Tests (Red phase)
4. T025-T029: User Story 1 Implementation (Green phase)
5. T030-T032: User Story 1 Benchmarks
6. **STOP and VALIDATE**: Password hashing and validation works independently

### Full Feature Critical Path (All User Stories)

1. Complete Setup + Foundational (T001-T011)
2. Complete User Story 1 (T012-T032) → Password management works
3. Complete User Story 2 (T033-T054) → JWT generation works
4. Complete User Story 3 (T055-T085) → Middleware protection works
5. Complete User Story 4 (T086-T099) → Token refresh works
6. Complete Polish (T100-T136) → Production ready

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (T001-T006)
2. Complete Phase 2: Foundational (T007-T011)
3. Complete Phase 3: User Story 1 (T012-T032)
4. **STOP and VALIDATE**: Test password hashing and validation independently
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Password management works (MVP!)
3. Add User Story 2 → Test independently → JWT generation added
4. Add User Story 3 → Test independently → Route protection added
5. Add User Story 4 → Test independently → Token refresh added
6. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together (T001-T011)
2. Once Foundational is done:
   - Developer A: User Story 1 (T012-T032) - Password management
   - Developer B: User Story 2 (T033-T054) - JWT generation (may need US1 for integration tests)
3. After US1 and US2 complete:
   - Developer A: User Story 3 (T055-T085) - Middleware
   - Developer B: User Story 4 (T086-T099) - Token refresh
4. Both developers: Polish phase (T100-T136) - split documentation and testing tasks

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- TDD cycle: Write tests (Red) → Implement (Green) → Benchmark/Document (Refactor)
- Verify tests fail before implementing (critical for TDD)
- Run tests after each implementation phase to verify Green phase
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- All exported functions require godoc comments
- Target 80%+ test coverage (constitutional requirement)
- Functions should be <50 lines (constitutional requirement)
- Performance targets: <200ms password hashing, <5ms JWT validation, <500ms token generation
- Security review required before production deployment
