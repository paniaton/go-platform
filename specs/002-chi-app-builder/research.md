# Research: Chi App Builder

**Date**: 2025-12-28
**Feature**: Chi App Builder
**Purpose**: Document technology decisions and best practices for implementation

## 1. Chi Router Integration

### Decision: Use Chi v5 with Functional Options Pattern

**Rationale**:
- Chi v5 is lightweight (~1000 LOC), production-tested (Cloudflare, Heroku, 99Designs)
- Zero external dependencies beyond Go stdlib
- Excellent performance: ~384 ns/op for parameterized routes
- Full stdlib compatibility with net/http
- Functional options pattern is more idiomatic in Go than traditional builders

**Alternatives Considered**:
- **Gorilla Mux**: More mature but archived/unmaintained
- **httprouter**: Faster but less composable, no middleware support
- **Echo/Gin**: Full frameworks with more opinions, conflicts with minimalist design
- **Traditional Builder Pattern**: Less idiomatic in Go, requires separate builder struct

**Implementation Approach**:
```go
type AppOption func(*Application) error

func NewApplication(options ...AppOption) (*Application, error) {
    app := &Application{
        router: chi.NewRouter(),
        // defaults
    }
    for _, opt := range options {
        if err := opt(app); err != nil {
            return nil, err
        }
    }
    return app, nil
}
```

### Route Registration Best Practices

**Decision**: Use `Route()` for groups, `Mount()` for composition

- **Individual routes**: Direct registration with `r.Get()`, `r.Post()`, etc.
- **Route groups**: Use `r.Route()` for shared prefixes and middleware
- **Modular APIs**: Use `r.Mount()` to compose independent routers
- **Middleware stacking**: All middleware via `Use()` BEFORE routes (Chi requirement)

**Conflict Detection**:
- Chi has limited built-in conflict detection (only for `Mount()`)
- **Decision**: Implement custom route registry to track and detect duplicates at registration time (fail-fast per clarification Q3)

### Middleware Execution Order

**Key Finding**: Chi middleware executes in registration order for requests, reverse order for responses

```go
r.Use(middleware.RequestID)   // 1st in, last out
r.Use(middleware.Logger)      // 2nd in, 2nd-to-last out
r.Use(middleware.Recoverer)   // 3rd in, first out
```

**Best Practice**: Order middleware by:
1. Request ID generation (cheapest, always first)
2. Logging (cheap, needed for debugging)
3. Recovery (must wrap everything)
4. Authentication (expensive, only for protected routes)

## 2. Builder Pattern Design

### Decision: Functional Options with Immutable Application

**Rationale**:
- Idiomatic Go pattern (popularized by Dave Cheney, Rob Pike)
- Type-safe configuration
- Easy to extend without breaking changes
- Clean default behavior
- No separate builder struct needed

**Immutability After Start()**:
- Per clarification Q2 and Q5: Lock routes and dependencies after `Start()` is called
- Prevents race conditions and unexpected runtime modifications
- Aligns with fail-fast design philosophy

**Error Handling**:
- Return errors immediately from option functions (fail-fast)
- Validate complete configuration in constructor
- Clear, contextual error messages per Constitution II

## 3. Dependency Injection Pattern

### Decision: Hybrid Context + Application Instance

**Application-Scoped Dependencies** (via app instance):
- Database connection pools
- Logger
- Configuration
- HTTP clients
- Caches

**Request-Scoped Dependencies** (via context):
- Database transactions
- Request IDs / correlation IDs
- User sessions
- Trace spans

**Type Safety**:
```go
type Application struct {
    config Config
    logger *logger.Logger
    server *Server
    router http.Handler  // Chi router

    // Dependency registry
    deps map[string]interface{}
    mu   sync.RWMutex
}
```

### Lifecycle Management

**Initialization Order** (per clarification Q4):
1. Infrastructure (config, logger)
2. Dependencies (database, cache, external services)
3. Services (business logic)
4. Routes and middleware
5. Server

**Shutdown Order** (reverse):
1. Stop accepting new requests (server.Shutdown)
2. Complete in-flight requests (within grace period)
3. Close dependencies (in reverse init order)
4. Cleanup resources

**Failure Handling** (per clarification Q4):
- Halt startup immediately on dependency initialization failure
- Return clear error indicating which dependency failed and why
- No degraded state operation

## 4. Performance Considerations

### Chi Router Performance

**Benchmark Data**:
- Parameterized routes: ~384 ns/op, 400 B/op, 2 allocs/op
- Static routes: ~395 ns/op, 400 B/op, 2 allocs/op
- Full GitHub API simulation: ~114 μs/op for 406 routes

**Performance Targets**:
- Application initialization: <500ms (SC-002)
- Request handling: 1,000+ req/sec with p95 <15ms (SC-005)
- Middleware overhead: <2ms per request (SC-006)

### Middleware Overhead

**Built-in Chi Middleware Costs**:
- RequestID: ~100-200 ns/op (negligible)
- Logger: ~1-2 μs/op (acceptable for observability)
- Recoverer: ~50-100 ns/op (negligible unless panic)
- Custom middleware: Measure individually

**Optimization Strategy**:
1. Benchmark baseline (no middleware)
2. Add middleware incrementally and measure
3. Order cheapest first
4. Apply expensive middleware only to routes that need them (use `Group()`)

### Builder Initialization

**Finding**: Functional options have minimal overhead (~10-50 ns per option)
- Negligible for application startup (done once)
- Direct construction is fastest but least flexible
- For hot-path objects (per-request), prefer direct construction

## 5. Integration with Existing Core Packages

### Config Package Integration

```go
type AppConfig struct {
    Server ServerConfig `yaml:"server"`
}

type ServerConfig struct {
    Port            int           `yaml:"port" default:"8080"`
    ReadTimeout     time.Duration `yaml:"read_timeout" default:"30s"`
    WriteTimeout    time.Duration `yaml:"write_timeout" default:"30s"`
    ShutdownTimeout time.Duration `yaml:"shutdown_timeout" default:"30s"`
}

// Load via core config package
cfg, err := config.Load[AppConfig]("config.yaml")
```

### Logger Package Integration

```go
// Application uses core logger
app := &Application{
    logger: logger.New(logger.Config{
        Level:  logger.LevelInfo,
        Output: os.Stdout,
    }),
}

// Built-in logging middleware uses app.logger
func (app *Application) loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        app.logger.Info("request started",
            "method", r.Method,
            "path", r.URL.Path,
            "remote", r.RemoteAddr)
        next.ServeHTTP(w, r)
        app.logger.Info("request completed",
            "duration", time.Since(start))
    })
}
```

### Error Package Integration

```go
// Middleware uses core error wrapping
func (app *Application) recoveryMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if err := recover(); err != nil {
                app.logger.Error("panic recovered",
                    "error", err,
                    "stack", errors.New("panic").(*errors.Error).StackTrace())
                http.Error(w, "Internal Server Error", 500)
            }
        }()
        next.ServeHTTP(w, r)
    })
}
```

### Server Package Integration

**Decision**: Add `app.go` to existing `pkg/server` package (per user request)

```go
// pkg/server/app.go
type Application struct {
    config Config
    logger *logger.Logger
    server *Server       // Existing Server from pkg/server/server.go
    router http.Handler  // Chi router wrapped as http.Handler
}
```

## 6. Anti-Patterns to Avoid

### Chi-Specific Anti-Patterns

1. **Middleware after routes** - Chi panics if `Use()` called after route definitions
   - **Solution**: Define all middleware first, or use `Group()` for incremental stacking

2. **Overusing context.WithValue** for app dependencies
   - **Solution**: Use app instance for application-scoped, context for request-scoped only

3. **Not using route groups for large APIs**
   - **Solution**: Use `Route()` and `Mount()` for organization and modularity

### Builder Pattern Anti-Patterns

1. **Mutable final objects** - Exposing setters after construction
   - **Solution**: Unexported fields, getters only, lock after Start()

2. **Silent failures** - Ignoring validation errors
   - **Solution**: Return errors immediately (fail-fast per Q3, Q4)

3. **Over-engineering simple cases**
   - **Solution**: Direct construction for simple structs, builder only when needed

### Dependency Injection Anti-Patterns

1. **Service Locator pattern** - Runtime type assertions, hidden dependencies
   - **Solution**: Explicit constructor injection

2. **God Object** - One struct with all dependencies
   - **Solution**: Compose smaller, focused components

3. **Over-injection** - Injecting internal implementation details
   - **Solution**: Initialize internal helpers in constructor, inject only external dependencies

## 7. Testing Strategy

### Test Types (per Constitution IV)

**Unit Tests**:
- Builder construction and validation
- Route registration logic
- Middleware chaining
- Dependency registration
- Target: 80%+ coverage

**Integration Tests**:
- Full application lifecycle (Init → Start → Shutdown)
- Dependency initialization order
- Graceful shutdown with in-flight requests
- Route conflict detection

**Performance Tests**:
- Application initialization time (<500ms)
- Request throughput (1,000+ req/sec)
- Middleware overhead (<2ms)
- Benchmark against baselines

### TDD Approach (per Constitution III)

**Red-Green-Refactor Cycle**:
1. **Red**: Write failing test for each acceptance scenario
2. **Green**: Implement minimum code to pass
3. **Refactor**: Clean up while keeping tests green

**Test Organization**:
- `app_test.go`: Builder and lifecycle tests
- `middleware_test.go`: Middleware functionality tests
- `integration_test.go`: End-to-end scenarios
- `benchmark_test.go`: Performance validation

## 8. Documentation Requirements

### Package Documentation (doc.go)

- Package overview with builder pattern example
- Integration with core library packages
- Middleware usage examples
- Dependency injection patterns

### Examples

**Basic Example** (`examples/chi-app/main.go`):
- Minimal application with routes
- Configuration loading
- Health check endpoint

**Advanced Example**:
- Dependency injection
- Custom middleware
- Route groups
- Graceful shutdown

### API Documentation

- Comprehensive godoc comments on all exported types
- Usage examples in comments
- Links to relevant core packages

## Summary

All research findings support the technical decisions made in the plan:

✅ Chi v5 with functional options pattern
✅ Hybrid dependency injection (context + app instance)
✅ Immutability after Start() with fail-fast validation
✅ Integration with existing core packages
✅ Performance targets achievable with Chi
✅ TDD methodology aligned with Constitution

**Next Steps**: Phase 1 - Design data model and contracts
