# Public API Contract: Chi App Builder

**Package**: `github.com/yourorg/go-platform/pkg/server`
**Date**: 2025-12-28

## Overview

This document defines the public API contract for the Chi App Builder. This is a Go library package, so the "API" refers to exported types, functions, and methods.

## Package-Level Functions

### NewApplication

Creates a new application with functional options.

```go
func NewApplication(options ...AppOption) (*Application, error)
```

**Parameters**:
- `options`: Variable number of functional options to configure the application

**Returns**:
- `*Application`: Configured application instance
- `error`: Validation error if configuration is invalid

**Errors**:
- Returns error if any option fails validation
- Returns error if configuration is incomplete/invalid
- Returns error if dependencies have circular references

**Example**:
```go
app, err := server.NewApplication(
    server.WithPort(":9000"),
    server.WithLogger(myLogger),
    server.WithCORS(true),
)
```

**Thread Safety**: Safe (creates new instance)

---

## Application Type

### Type Definition

```go
type Application struct {
    // unexported fields
}
```

**Design**: All fields unexported to enforce immutability. Access via getter methods only.

### Methods

#### Start

Starts the HTTP server and begins accepting requests.

```go
func (app *Application) Start() error
```

**Behavior**:
- Initializes all registered dependencies in order
- Locks routes and dependencies (no further registration allowed)
- Starts HTTP server on configured port
- Sets started flag to true

**Returns**:
- `error`: If dependency initialization fails or server fails to start

**Errors**:
- Dependency initialization failure: `"dependency 'name' failed to initialize: {reason}"`
- Port already in use: `"failed to start server: {reason}"`
- Already started: `"application already started"`

**Post-Conditions**:
- started=true
- Server listening on configured port
- All dependencies initialized
- Routes and dependencies locked

**Thread Safety**: Safe (protected by mutex)

**Example**:
```go
if err := app.Start(); err != nil {
    log.Fatal("failed to start:", err)
}
```

---

#### Shutdown

Gracefully shuts down the server and cleans up resources.

```go
func (app *Application) Shutdown(ctx context.Context) error
```

**Parameters**:
- `ctx`: Context with optional timeout for graceful shutdown

**Behavior**:
- Stops accepting new connections
- Waits for in-flight requests to complete (up to context timeout)
- Closes dependencies in reverse initialization order
- Calls cleanup functions for each dependency

**Returns**:
- `error`: If shutdown encounters errors (logs but doesn't fail on cleanup errors)

**Errors**:
- Not started: `"application not started"`
- Timeout exceeded: `"shutdown timeout exceeded"`

**Example**:
```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

if err := app.Shutdown(ctx); err != nil {
    log.Error("shutdown error:", err)
}
```

**Thread Safety**: Safe

---

#### Get

Registers a GET route.

```go
func (app *Application) Get(pattern string, handler http.HandlerFunc) error
```

**Parameters**:
- `pattern`: URL pattern (Chi syntax, e.g., `/users/{id}`)
- `handler`: Handler function to execute

**Returns**:
- `error`: If route conflicts or application already started

**Errors**:
- Duplicate route: `"route conflict: GET {pattern} already registered"`
- Already started: `"routes locked after Start()"`
- Invalid pattern: `"invalid route pattern: {pattern}"`

**Thread Safety**: Safe (checks started flag with mutex)

**Example**:
```go
err := app.Get("/users", func(w http.ResponseWriter, r *http.Request) {
    // handle request
})
```

---

#### Post, Put, Delete, Patch, Options

Same signature as `Get()`, for respective HTTP methods.

```go
func (app *Application) Post(pattern string, handler http.HandlerFunc) error
func (app *Application) Put(pattern string, handler http.HandlerFunc) error
func (app *Application) Delete(pattern string, handler http.HandlerFunc) error
func (app *Application) Patch(pattern string, handler http.HandlerFunc) error
func (app *Application) Options(pattern string, handler http.HandlerFunc) error
```

---

#### Group

Creates a route group with shared prefix and middleware.

```go
func (app *Application) Group(prefix string, fn func(r Router)) error
```

**Parameters**:
- `prefix`: Shared path prefix (e.g., `/api/v1`)
- `fn`: Function that registers routes on the group

**Returns**:
- `error`: If group creation fails or application already started

**Example**:
```go
err := app.Group("/api/v1", func(r server.Router) {
    r.Get("/users", listUsers)
    r.Post("/users", createUser)
})
```

**Thread Safety**: Safe

---

#### RegisterDependency

Registers a dependency with initialization and optional cleanup.

```go
func (app *Application) RegisterDependency(name string, init func() (interface{}, error), cleanup func() error) error
```

**Parameters**:
- `name`: Unique identifier for dependency
- `init`: Initialization function (called at Start())
- `cleanup`: Optional cleanup function (called at Shutdown())

**Returns**:
- `error`: If name conflicts or application already started

**Errors**:
- Duplicate name: `"dependency '{name}' already registered"`
- Already started: `"dependencies locked after Start()"`
- Nil init: `"init function cannot be nil"`

**Example**:
```go
err := app.RegisterDependency("database",
    func() (interface{}, error) {
        return sql.Open("postgres", connStr)
    },
    func() error {
        return db.Close()
    },
)
```

**Thread Safety**: Safe

---

#### GetDependency

Retrieves an initialized dependency by name.

```go
func (app *Application) GetDependency(name string) (interface{}, error)
```

**Parameters**:
- `name`: Dependency identifier

**Returns**:
- `interface{}`: Dependency instance (must be type-asserted)
- `error`: If dependency not found or not initialized

**Errors**:
- Not found: `"dependency '{name}' not found"`
- Not initialized: `"dependency '{name}' not initialized (Start() not called)"`

**Example**:
```go
dep, err := app.GetDependency("database")
if err != nil {
    return err
}
db := dep.(*sql.DB)
```

**Thread Safety**: Safe (protected by RWMutex)

---

#### Logger

Returns the application's logger instance.

```go
func (app *Application) Logger() *logger.Logger
```

**Returns**:
- `*logger.Logger`: The application's logger

**Thread Safety**: Safe (immutable after Build())

---

#### Config

Returns the application's configuration.

```go
func (app *Application) Config() Config
```

**Returns**:
- `Config`: Copy of configuration (value, not pointer)

**Thread Safety**: Safe (returns copy)

---

## Functional Options

### WithPort

Sets the HTTP server port.

```go
func WithPort(port string) AppOption
```

**Parameters**:
- `port`: Port string (e.g., `:8080`, `localhost:9000`)

**Example**:
```go
app, _ := server.NewApplication(
    server.WithPort(":9000"),
)
```

---

### WithLogger

Sets a custom logger.

```go
func WithLogger(log *logger.Logger) AppOption
```

**Parameters**:
- `log`: Logger instance from core logger package

**Example**:
```go
log := logger.New(logger.Config{Level: logger.LevelDebug})
app, _ := server.NewApplication(
    server.WithLogger(log),
)
```

---

### WithTimeouts

Sets read, write, and shutdown timeouts.

```go
func WithTimeouts(read, write, shutdown time.Duration) AppOption
```

**Parameters**:
- `read`: Maximum duration to read request
- `write`: Maximum duration to write response
- `shutdown`: Maximum duration for graceful shutdown

**Example**:
```go
app, _ := server.NewApplication(
    server.WithTimeouts(30*time.Second, 30*time.Second, 45*time.Second),
)
```

---

### WithCORS

Enables CORS middleware.

```go
func WithCORS(enabled bool) AppOption
```

**Parameters**:
- `enabled`: Whether to enable CORS middleware

**Example**:
```go
app, _ := server.NewApplication(
    server.WithCORS(true),
)
```

---

### WithCORSConfig

Enables CORS with custom configuration.

```go
func WithCORSConfig(allowedOrigins []string, allowedMethods []string, allowedHeaders []string) AppOption
```

**Parameters**:
- `allowedOrigins`: List of allowed origins (e.g., `["https://example.com"]`)
- `allowedMethods`: List of allowed HTTP methods
- `allowedHeaders`: List of allowed headers

**Example**:
```go
app, _ := server.NewApplication(
    server.WithCORSConfig(
        []string{"https://example.com"},
        []string{"GET", "POST"},
        []string{"Content-Type", "Authorization"},
    ),
)
```

---

### WithRecovery

Enables/disables panic recovery middleware.

```go
func WithRecovery(enabled bool) AppOption
```

**Parameters**:
- `enabled`: Whether to enable recovery middleware (default: true)

---

### WithLogging

Enables/disables request logging middleware.

```go
func WithLogging(enabled bool) AppOption
```

**Parameters**:
- `enabled`: Whether to enable logging middleware (default: true)

---

### WithTracing

Enables/disables request tracing middleware.

```go
func WithTracing(enabled bool) AppOption
```

**Parameters**:
- `enabled`: Whether to enable tracing middleware (default: false)

---

## Router Interface

Interface exposed to route group functions.

```go
type Router interface {
    Get(pattern string, handler http.HandlerFunc) error
    Post(pattern string, handler http.HandlerFunc) error
    Put(pattern string, handler http.HandlerFunc) error
    Delete(pattern string, handler http.HandlerFunc) error
    Patch(pattern string, handler http.HandlerFunc) error
    Options(pattern string, handler http.HandlerFunc) error
}
```

**Usage**: Passed to Group() function callbacks for route registration.

---

## Config Type

Configuration struct (returned by Application.Config()).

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

**Fields**: All exported for reading, but Config is returned by value (immutable).

---

## Error Types

### ValidationError

Returned when configuration or routes are invalid.

```go
type ValidationError struct {
    Field   string
    Value   interface{}
    Message string
}

func (e *ValidationError) Error() string
```

**Example**:
```go
if err != nil {
    var validationErr *server.ValidationError
    if errors.As(err, &validationErr) {
        fmt.Printf("Invalid %s: %s\n", validationErr.Field, validationErr.Message)
    }
}
```

---

### RouteConflictError

Returned when duplicate routes are registered.

```go
type RouteConflictError struct {
    Method  string
    Pattern string
}

func (e *RouteConflictError) Error() string
```

---

### DependencyError

Returned when dependency operations fail.

```go
type DependencyError struct {
    Name    string
    Message string
}

func (e *DependencyError) Error() string
```

---

## Usage Examples

### Minimal Application

```go
package main

import (
    "net/http"
    "github.com/yourorg/go-platform/pkg/server"
)

func main() {
    app, err := server.NewApplication()
    if err != nil {
        panic(err)
    }

    app.Get("/", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Hello, World!"))
    })

    if err := app.Start(); err != nil {
        panic(err)
    }
}
```

### Full-Featured Application

```go
package main

import (
    "context"
    "database/sql"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/yourorg/go-platform/pkg/logger"
    "github.com/yourorg/go-platform/pkg/server"
)

func main() {
    // Create logger
    log := logger.New(logger.Config{
        Level:  logger.LevelInfo,
        Output: os.Stdout,
    })

    // Create application
    app, err := server.NewApplication(
        server.WithPort(":8080"),
        server.WithLogger(log),
        server.WithTimeouts(30*time.Second, 30*time.Second, 30*time.Second),
        server.WithCORS(true),
        server.WithRecovery(true),
        server.WithLogging(true),
    )
    if err != nil {
        log.Error("failed to create app", "error", err)
        os.Exit(1)
    }

    // Register dependency
    app.RegisterDependency("database",
        func() (interface{}, error) {
            return sql.Open("postgres", os.Getenv("DATABASE_URL"))
        },
        func() error {
            dep, _ := app.GetDependency("database")
            return dep.(*sql.DB).Close()
        },
    )

    // Register routes
    app.Get("/health", healthHandler)

    app.Group("/api/v1", func(r server.Router) {
        r.Get("/users", listUsersHandler(app))
        r.Post("/users", createUserHandler(app))
    })

    // Start server
    go func() {
        if err := app.Start(); err != nil {
            log.Error("server failed", "error", err)
            os.Exit(1)
        }
    }()

    // Graceful shutdown
    sig := make(chan os.Signal, 1)
    signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
    <-sig

    log.Info("shutting down...")
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := app.Shutdown(ctx); err != nil {
        log.Error("shutdown error", "error", err)
        os.Exit(1)
    }

    log.Info("shutdown complete")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("OK"))
}

func listUsersHandler(app *server.Application) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        dep, _ := app.GetDependency("database")
        db := dep.(*sql.DB)

        // Query users...
        app.Logger().Info("listing users")
    }
}

func createUserHandler(app *server.Application) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // Create user...
    }
}
```

---

## Version Compatibility

**Minimum Go Version**: 1.24.1 (matches core library packages)

**Dependencies**:
- Chi router: v5.0.0+
- Core library packages: Same version as this package

**Stability**: This API will follow semantic versioning. Breaking changes will increment the major version.

---

## Thread Safety Guarantee

| Operation | Thread-Safe | Notes |
|-----------|-------------|-------|
| NewApplication() | Yes | Creates new instance |
| Start() | Yes | Protected by mutex |
| Shutdown() | Yes | Protected by mutex |
| Get/Post/Put/Delete() | Yes | Checks started flag with mutex |
| Group() | Yes | Checks started flag with mutex |
| RegisterDependency() | Yes | Checks started flag with mutex |
| GetDependency() | Yes | Protected by RWMutex |
| Logger() | Yes | Immutable after creation |
| Config() | Yes | Returns copy |
| Concurrent requests | Yes | Application is immutable during operation |

---

## Performance Characteristics

| Operation | Complexity | Notes |
|-----------|------------|-------|
| NewApplication() | O(1) | Constant time initialization |
| Route registration | O(n) | Must check for conflicts (n = existing routes) |
| Dependency registration | O(n) | Must check for duplicates (n = existing deps) |
| Start() | O(d) | Initialize d dependencies serially |
| Request handling | O(m) | Execute m middleware + handler |
| Shutdown() | O(d) | Cleanup d dependencies in reverse order |

**Target Performance** (from spec):
- Initialization: <500ms
- Request throughput: 1,000+ req/sec
- Middleware overhead: <2ms
