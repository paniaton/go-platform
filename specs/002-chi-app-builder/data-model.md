# Data Model: Chi App Builder

**Date**: 2025-12-28
**Feature**: Chi App Builder

## Overview

The Chi App Builder is a library package that provides structs and types for building HTTP applications. This document describes the key entities, their relationships, and validation rules.

## Core Entities

### 1. Application

Represents a complete, runnable HTTP application with integrated router, server, dependencies, and lifecycle management.

**Struct Definition**:
```go
type Application struct {
    config  Config
    logger  *logger.Logger
    server  *Server          // From pkg/server/server.go
    router  http.Handler     // Chi router wrapped as http.Handler

    // Dependency management
    dependencies map[string]*dependency
    depsMu       sync.RWMutex

    // Lifecycle state
    started bool
    mu      sync.RWMutex
}
```

**Fields**:
- `config`: Application configuration (port, timeouts, defaults)
- `logger`: Structured logger from core logger package
- `server`: HTTP server instance from existing server package
- `router`: Chi router instance wrapped as http.Handler
- `dependencies`: Registry of injected dependencies (DB, cache, etc.)
- `depsMu`: Protects dependency map for concurrent access
- `started`: Flag indicating if Start() has been called (immutability gate)
- `mu`: Protects started flag

**Validation Rules**:
- Config must be valid before Build()
- Logger must not be nil
- Router must not be nil
- Dependencies must initialize successfully before Start()
- Once started=true, no new routes or dependencies can be registered

**State Transitions**:
```
[Created] --Build()--> [Configured] --Start()--> [Running] --Shutdown()--> [Stopped]
                            |                         |
                            +-- Add Routes            +-- Process Requests
                            +-- Add Dependencies      +-- No new routes/deps
```

### 2. Builder

Fluent API for constructing an Application instance with functional options pattern.

**Struct Definition**:
```go
type Builder struct {
    config       Config
    logger       *logger.Logger
    router       chi.Router
    routes       []route
    middleware   []func(http.Handler) http.Handler
    dependencies map[string]*dependency
    errors       []error
}
```

**Fields**:
- `config`: Configuration being built
- `logger`: Logger instance (injected or created with defaults)
- `router`: Chi router instance
- `routes`: List of registered routes (for conflict detection)
- `middleware`: List of global middleware functions
- `dependencies`: Dependencies to be registered
- `errors`: Collected validation errors

**Validation Rules**:
- Port must be valid format (`:8080` or `0.0.0.0:8080`)
- Timeouts must be positive durations
- No duplicate routes (method + pattern combination)
- No circular dependencies
- All required dependencies present before Build()

**Lifecycle**:
- Builder is mutable during construction
- Build() creates immutable Application
- Builder can be reused to create multiple Applications

### 3. Route

Represents a single HTTP endpoint with method, pattern, handler, and middleware.

**Struct Definition**:
```go
type route struct {
    method      string
    pattern     string
    handler     http.HandlerFunc
    middleware  []func(http.Handler) http.Handler
}
```

**Fields**:
- `method`: HTTP method (GET, POST, PUT, DELETE, PATCH, OPTIONS)
- `pattern`: URL pattern (e.g., `/users/{id}`, `/api/v1/*`)
- `handler`: Handler function to execute
- `middleware`: Route-specific middleware (applied in addition to global)

**Validation Rules**:
- Method must be valid HTTP method
- Pattern must not conflict with existing routes
- Handler must not be nil
- Pattern must be valid Chi route pattern

**Uniqueness**:
- Combination of (method, pattern) must be unique across all routes
- Checked at registration time (fail-fast per clarification Q3)

### 4. RouteGroup

Represents a collection of routes sharing a path prefix and middleware chain.

**Struct Definition**:
```go
type RouteGroup struct {
    prefix     string
    middleware []func(http.Handler) http.Handler
    routes     []route
}
```

**Fields**:
- `prefix`: Shared path prefix (e.g., `/api/v1`, `/admin`)
- `middleware`: Middleware applied to all routes in group
- `routes`: Routes belonging to this group

**Validation Rules**:
- Prefix must start with `/`
- Prefix must not end with `/` (unless root)
- No duplicate routes within group

**Relationships**:
- RouteGroup contains many Routes
- Routes inherit group's prefix and middleware

### 5. Dependency

Represents an injectable dependency with lifecycle management.

**Struct Definition**:
```go
type dependency struct {
    name     string
    instance interface{}
    init     func() (interface{}, error)
    cleanup  func() error
    order    int  // Initialization order
}
```

**Fields**:
- `name`: Unique identifier for dependency (e.g., "database", "cache")
- `instance`: Initialized dependency instance
- `init`: Initialization function (called at Start())
- `cleanup`: Cleanup function (called at Shutdown() in reverse order)
- `order`: Initialization order (dependencies init in ascending order)

**Validation Rules**:
- Name must be unique across all dependencies
- Init function must not be nil
- Cleanup function can be nil (optional)
- No circular dependencies (checked via topological sort)

**Lifecycle**:
1. **Registration**: Dependency added to builder before Start()
2. **Initialization**: Init() called at Start() in dependency order
3. **Active**: Instance available to handlers via context or app
4. **Cleanup**: Cleanup() called at Shutdown() in reverse order

**State Transitions**:
```
[Registered] --Start()--> [Initializing] --Success--> [Active] --Shutdown()--> [Cleaned Up]
                             |
                             +--Failure--> [Failed] (halt startup)
```

### 6. Config

Application configuration with defaults and validation.

**Struct Definition**:
```go
type Config struct {
    Port            string
    ReadTimeout     time.Duration
    WriteTimeout    time.Duration
    ShutdownTimeout time.Duration
    EnableCORS      bool
    EnableRecovery  bool
    EnableLogging   bool
    EnableTracing   bool
}
```

**Fields**:
- `Port`: HTTP server port (default: `:8080`)
- `ReadTimeout`: Max duration to read request (default: 30s)
- `WriteTimeout`: Max duration to write response (default: 30s)
- `ShutdownTimeout`: Max duration to wait for graceful shutdown (default: 30s)
- `EnableCORS`: Enable CORS middleware (default: false)
- `EnableRecovery`: Enable panic recovery middleware (default: true)
- `EnableLogging`: Enable request logging middleware (default: true)
- `EnableTracing`: Enable request tracing middleware (default: false)

**Validation Rules**:
- Port must be valid format (`:8080`, `0.0.0.0:8080`, `localhost:8080`)
- All timeout values must be positive
- ShutdownTimeout must be at least 1 second

**Defaults** (per FR-005):
- Port: `:8080`
- ReadTimeout: 30 seconds
- WriteTimeout: 30 seconds
- ShutdownTimeout: 30 seconds
- EnableRecovery: true (safety first)
- EnableLogging: true (observability)

### 7. Middleware

Represents a function that wraps HTTP handlers for cross-cutting concerns.

**Type Definition**:
```go
type Middleware func(http.Handler) http.Handler
```

**Built-in Middleware Types**:

**LoggingMiddleware**:
- Logs request method, path, status code, duration, correlation ID
- Integrates with app.logger (structured logging)
- Fields: method, path, status, duration_ms, correlation_id

**RecoveryMiddleware**:
- Recovers from panics in handlers
- Logs panic with stack trace
- Returns 500 Internal Server Error
- Prevents server crash

**CORSMiddleware**:
- Configurable allowed origins, methods, headers
- Handles preflight OPTIONS requests
- Adds CORS headers to responses

**TracingMiddleware**:
- Generates unique correlation ID per request
- Adds correlation ID to context and response headers
- Enables distributed tracing

**Validation Rules**:
- Middleware must not be nil
- Middleware must call next.ServeHTTP() (unless intentionally blocking)
- Middleware must be registered before routes (Chi constraint)

**Execution Order**:
- Request: Middleware executes in registration order (FIFO)
- Response: Middleware executes in reverse order (LIFO)

## Relationships

```
Application (1) ---- contains ----> (1) Router (Chi)
     |
     +---- has -----> (1) Config
     |
     +---- has -----> (1) Logger
     |
     +---- has -----> (1) Server
     |
     +---- contains ----> (0..*) Dependencies
     |
     +---- manages ----> (0..*) Routes

RouteGroup (1) ---- contains ----> (0..*) Routes
     |
     +---- has ----> (0..*) Middleware

Route (1) ---- has ----> (1) Handler
     |
     +---- has ----> (0..*) Middleware

Dependency (1) ---- provides ----> (1) Instance
     |
     +---- has ----> (1) Init Function
     |
     +---- has ----> (0..1) Cleanup Function
```

## Invariants

### Application Invariants

1. **Immutability After Start**: Once `started=true`, routes and dependencies cannot be modified
2. **Logger Not Nil**: Application must always have a valid logger
3. **Router Not Nil**: Application must always have a valid router
4. **Single Start**: Start() can only be called once successfully
5. **Shutdown After Start**: Shutdown() can only be called if Start() succeeded

### Builder Invariants

1. **No Duplicate Routes**: Combination of (method, pattern) must be unique
2. **Valid Config**: All configuration values must pass validation before Build()
3. **No Circular Dependencies**: Dependency graph must be acyclic
4. **Error Collection**: Validation errors collected but Build() fails if any exist

### Route Invariants

1. **Valid Method**: Must be GET, POST, PUT, DELETE, PATCH, or OPTIONS
2. **Non-Nil Handler**: Handler function must not be nil
3. **Pattern Format**: Must be valid Chi route pattern
4. **Uniqueness**: (method, pattern) combination unique across application

### Dependency Invariants

1. **Unique Names**: Dependency names must be unique
2. **Init Order**: Dependencies with lower order value initialize first
3. **Cleanup Reverse**: Cleanup happens in reverse initialization order
4. **Fail-Fast**: Any initialization failure halts startup (per clarification Q4)

## Concurrency Model

### Thread-Safe Operations

**Application**:
- Reading config, logger, router: Safe (immutable after Build())
- Accessing dependencies: Protected by depsMu (RWMutex)
- Checking started flag: Protected by mu (RWMutex)
- Registering routes/deps after Start(): Protected by mutex, returns error

**Builder**:
- All operations: **Not thread-safe** (single-threaded construction assumed)
- Build(): Creates immutable Application (becomes thread-safe)

**Dependencies**:
- Registration: Serial (during builder construction)
- Initialization: Serial (one at a time, in order)
- Access: Concurrent reads (after initialization)
- Cleanup: Serial (in reverse order)

### Synchronization Points

1. **Build()**: Transition from mutable builder to immutable application
2. **Start()**: Lock routes and dependencies, initialize dependencies serially
3. **Shutdown()**: Wait for in-flight requests, cleanup dependencies serially
4. **Route Registration After Start()**: Mutex check on started flag, fail if true

## Validation Summary

| Entity | Validation Point | Enforced By |
|--------|------------------|-------------|
| Application | Build() | Builder validates config, routes, deps |
| Route | Registration | Builder checks uniqueness, pattern validity |
| Dependency | Registration | Builder checks uniqueness, no cycles |
| Dependency Init | Start() | Application calls init(), halts on failure |
| Config | Build() | Builder validates timeouts, port format |
| Middleware | Registration | Builder checks not nil |

## Edge Case Handling

### Duplicate Routes (per clarification Q3)
- **Detection**: At registration time (fail-fast)
- **Action**: Return error immediately
- **Message**: "route conflict: GET /users already registered"

### Dependency Init Failure (per clarification Q4)
- **Detection**: During Start() when calling init()
- **Action**: Halt startup immediately
- **Message**: "dependency 'database' failed to initialize: connection refused"

### Route/Dep After Start (per clarifications Q2, Q5)
- **Detection**: Check started flag before modification
- **Action**: Return error
- **Message**: "routes locked after Start()", "dependencies locked after Start()"

### Invalid Configuration
- **Detection**: During Build()
- **Action**: Return validation error before creating Application
- **Message**: "invalid port format: 'invalid'" or "timeout must be positive"

### Panic in Handler
- **Detection**: Recovery middleware catches panic
- **Action**: Log with stack trace, return 500 error, continue serving other requests
- **Message**: Logged error with full panic details and stack trace

### Graceful Shutdown Timeout
- **Detection**: Context timeout during Shutdown()
- **Action**: Terminate remaining requests, log warning, exit
- **Message**: "graceful shutdown timeout exceeded, {N} requests terminated"

## Type Definitions Summary

```go
// Core types
type Application struct { /* see above */ }
type Builder struct { /* see above */ }
type Config struct { /* see above */ }

// Route types
type route struct { /* see above */ }
type RouteGroup struct { /* see above */ }

// Dependency types
type dependency struct { /* see above */ }
type DependencyOption func(*dependency)

// Middleware type
type Middleware func(http.Handler) http.Handler

// Functional options
type AppOption func(*Application) error
type ConfigOption func(*Config)

// Context keys for request-scoped data
type contextKey string
const (
    correlationIDKey contextKey = "correlation_id"
    dependencyKey    contextKey = "dependency"
)
```

## Next Steps

With the data model defined, Phase 1 will continue with:
1. API contracts (REST endpoints if applicable)
2. Quickstart guide
3. Update agent context with Chi router technology
