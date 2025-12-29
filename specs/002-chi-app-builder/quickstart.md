# Quickstart Guide: Chi App Builder

**Date**: 2025-12-28
**Estimated Reading Time**: 10 minutes
**Target Audience**: Developers familiar with Go and HTTP services

## Overview

The Chi App Builder provides a simple, opinionated way to build HTTP applications in Go by integrating routing, configuration, logging, error handling, and server lifecycle management into a single, easy-to-use API.

**What You'll Learn**:
- Create your first application in under 20 lines of code
- Register HTTP routes and route groups
- Add middleware for logging, recovery, and CORS
- Inject dependencies like databases
- Handle graceful shutdown

## Prerequisites

- Go 1.24.1 or later
- Familiarity with Go HTTP handlers
- Basic understanding of middleware concepts

## Installation

```bash
# This is part of the go-platform repository
cd /path/to/go-platform
go mod tidy
```

## Your First Application (5 minutes)

### Step 1: Create Main File

Create `main.go`:

```go
package main

import (
    "net/http"
    "github.com/yourorg/go-platform/pkg/server"
)

func main() {
    // Create application with defaults
    app, err := server.NewApplication()
    if err != nil {
        panic(err)
    }

    // Register a simple route
    app.Get("/", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Hello, World!"))
    })

    // Start the server
    if err := app.Start(); err != nil {
        panic(err)
    }
}
```

### Step 2: Run

```bash
go run main.go
```

Output:
```
{"time":"2025-12-28T...","level":"INFO","msg":"server starting","port":":8080"}
```

### Step 3: Test

```bash
curl http://localhost:8080/
# Output: Hello, World!
```

**What Just Happened?**
- `NewApplication()` created an app with sensible defaults (port 8080, logging enabled, recovery enabled)
- `app.Get()` registered a GET route at `/`
- `app.Start()` started the HTTP server and began accepting requests

---

## Adding Configuration (3 minutes)

### Custom Port and Timeouts

```go
package main

import (
    "net/http"
    "time"
    "github.com/yourorg/go-platform/pkg/server"
)

func main() {
    app, err := server.NewApplication(
        server.WithPort(":9000"),                    // Custom port
        server.WithTimeouts(                          // Custom timeouts
            30*time.Second,  // read
            30*time.Second,  // write
            45*time.Second,  // shutdown
        ),
        server.WithCORS(true),                        // Enable CORS
    )
    if err != nil {
        panic(err)
    }

    app.Get("/", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Hello on port 9000!"))
    })

    app.Start()
}
```

### Using Configuration Files

Load config from YAML using the core config package:

```go
package main

import (
    "time"
    "github.com/yourorg/go-platform/pkg/config"
    "github.com/yourorg/go-platform/pkg/server"
)

type AppConfig struct {
    Server ServerConfig `yaml:"server"`
}

type ServerConfig struct {
    Port            string        `yaml:"port" default:":8080"`
    ReadTimeout     time.Duration `yaml:"read_timeout" default:"30s"`
    WriteTimeout    time.Duration `yaml:"write_timeout" default:"30s"`
    ShutdownTimeout time.Duration `yaml:"shutdown_timeout" default:"30s"`
}

func main() {
    // Load configuration
    cfg, err := config.Load[AppConfig]("config.yaml")
    if err != nil {
        panic(err)
    }

    // Create application with loaded config
    app, err := server.NewApplication(
        server.WithPort(cfg.Server.Port),
        server.WithTimeouts(
            cfg.Server.ReadTimeout,
            cfg.Server.WriteTimeout,
            cfg.Server.ShutdownTimeout,
        ),
    )
    if err != nil {
        panic(err)
    }

    // ... register routes and start
}
```

`config.yaml`:
```yaml
server:
  port: ":9000"
  read_timeout: "60s"
  write_timeout: "60s"
  shutdown_timeout: "45s"
```

---

## Registering Routes (5 minutes)

### Individual Routes

```go
app.Get("/users", listUsers)
app.Post("/users", createUser)
app.Get("/users/{id}", getUser)
app.Put("/users/{id}", updateUser)
app.Delete("/users/{id}", deleteUser)

func getUser(w http.ResponseWriter, r *http.Request) {
    // Extract path parameter
    userID := chi.URLParam(r, "id")
    w.Write([]byte("User ID: " + userID))
}
```

### Route Groups

Group related routes with shared prefix:

```go
app.Group("/api/v1", func(r server.Router) {
    // All routes here have /api/v1 prefix
    r.Get("/users", listUsers)          // GET /api/v1/users
    r.Post("/users", createUser)        // POST /api/v1/users
    r.Get("/users/{id}", getUser)       // GET /api/v1/users/{id}
})

app.Group("/api/v2", func(r server.Router) {
    r.Get("/users", listUsersV2)        // GET /api/v2/users
})
```

### Nested Groups

```go
app.Group("/api", func(r server.Router) {
    r.Group("/v1", func(r server.Router) {
        r.Get("/users", listUsersV1)    // GET /api/v1/users
    })
    r.Group("/v2", func(r server.Router) {
        r.Get("/users", listUsersV2)    // GET /api/v2/users
    })
})
```

---

## Adding Middleware (5 minutes)

### Built-in Middleware

Middleware is enabled by default, but you can configure it:

```go
app, err := server.NewApplication(
    server.WithLogging(true),        // Request logging (default: true)
    server.WithRecovery(true),       // Panic recovery (default: true)
    server.WithCORS(true),           // CORS headers (default: false)
    server.WithTracing(true),        // Correlation IDs (default: false)
)
```

### What Each Middleware Does

**Logging Middleware** (default: enabled):
- Logs every request with method, path, status, duration
- Uses structured logging (JSON format)
- Adds correlation ID to logs

**Recovery Middleware** (default: enabled):
- Catches panics in handlers
- Logs panic with stack trace
- Returns 500 Internal Server Error
- Prevents server crash

**CORS Middleware** (default: disabled):
- Adds CORS headers to responses
- Handles preflight OPTIONS requests
- Configurable allowed origins, methods, headers

**Tracing Middleware** (default: disabled):
- Generates unique correlation ID per request
- Adds `X-Correlation-ID` header to responses
- Enables distributed tracing

### Custom CORS Configuration

```go
app, err := server.NewApplication(
    server.WithCORSConfig(
        []string{"https://example.com", "https://app.example.com"},
        []string{"GET", "POST", "PUT", "DELETE"},
        []string{"Content-Type", "Authorization"},
    ),
)
```

---

## Dependency Injection (10 minutes)

### Registering Dependencies

Inject external services like databases, caches, HTTP clients:

```go
package main

import (
    "database/sql"
    "os"
    "github.com/yourorg/go-platform/pkg/server"
    _ "github.com/lib/pq"
)

func main() {
    app, _ := server.NewApplication()

    // Register database dependency
    app.RegisterDependency("database",
        // Init function (called at Start())
        func() (interface{}, error) {
            return sql.Open("postgres", os.Getenv("DATABASE_URL"))
        },
        // Cleanup function (called at Shutdown())
        func() error {
            dep, _ := app.GetDependency("database")
            db := dep.(*sql.DB)
            return db.Close()
        },
    )

    // Register cache dependency
    app.RegisterDependency("cache",
        func() (interface{}, error) {
            return NewCache(), nil
        },
        func() error {
            dep, _ := app.GetDependency("cache")
            cache := dep.(*Cache)
            return cache.Close()
        },
    )

    // ... register routes and start
}
```

### Using Dependencies in Handlers

**Option 1: Closure Pattern** (Recommended)

```go
func listUsersHandler(app *server.Application) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // Access dependency
        dep, err := app.GetDependency("database")
        if err != nil {
            http.Error(w, "Internal error", 500)
            return
        }
        db := dep.(*sql.DB)

        // Use database
        rows, err := db.Query("SELECT * FROM users")
        if err != nil {
            app.Logger().Error("query failed", "error", err)
            http.Error(w, "Internal error", 500)
            return
        }
        defer rows.Close()

        // ... process rows and return response
    }
}

// Register with closure
app.Get("/users", listUsersHandler(app))
```

**Option 2: Pass via Context** (For middleware-injected dependencies)

```go
// Middleware adds dependency to context
func DatabaseMiddleware(app *server.Application) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            dep, _ := app.GetDependency("database")
            db := dep.(*sql.DB)

            ctx := context.WithValue(r.Context(), "db", db)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

// Handler extracts from context
func listUsers(w http.ResponseWriter, r *http.Request) {
    db := r.Context().Value("db").(*sql.DB)
    // ... use database
}
```

### Dependency Initialization Order

Dependencies initialize in **registration order**:

```go
app.RegisterDependency("config", initConfig, nil)       // 1st
app.RegisterDependency("database", initDatabase, nil)   // 2nd (after config)
app.RegisterDependency("cache", initCache, nil)         // 3rd (after database)
```

At shutdown, cleanup happens in **reverse order**:
1. cache cleanup
2. database cleanup
3. config cleanup

### Dependency Initialization Failure

If any dependency fails to initialize, **startup halts immediately**:

```go
app.RegisterDependency("database",
    func() (interface{}, error) {
        db, err := sql.Open("postgres", connStr)
        if err != nil {
            return nil, err  // Startup fails here
        }
        return db, nil
    },
    nil,
)

err := app.Start()
// If database connection fails: err = "dependency 'database' failed to initialize: connection refused"
```

---

## Graceful Shutdown (5 minutes)

### Basic Shutdown

```go
package main

import (
    "context"
    "os"
    "os/signal"
    "syscall"
    "time"
    "github.com/yourorg/go-platform/pkg/server"
)

func main() {
    app, _ := server.NewApplication()

    app.Get("/", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Hello!"))
    })

    // Start server in goroutine
    go func() {
        if err := app.Start(); err != nil {
            panic(err)
        }
    }()

    // Wait for interrupt signal
    sig := make(chan os.Signal, 1)
    signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
    <-sig

    // Graceful shutdown with timeout
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := app.Shutdown(ctx); err != nil {
        app.Logger().Error("shutdown error", "error", err)
    }

    app.Logger().Info("shutdown complete")
}
```

### What Happens During Shutdown?

1. **Stop accepting new requests** - Server stops listening
2. **Complete in-flight requests** - Wait for active requests (up to timeout)
3. **Cleanup dependencies** - Call cleanup functions in reverse order
4. **Log completion** - Log shutdown event

If timeout expires with active requests:
- Remaining requests are terminated
- Warning logged: "shutdown timeout exceeded"
- Application exits

---

## Complete Example

Putting it all together:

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

    "github.com/go-chi/chi/v5"
    "github.com/yourorg/go-platform/pkg/config"
    "github.com/yourorg/go-platform/pkg/logger"
    "github.com/yourorg/go-platform/pkg/server"
    _ "github.com/lib/pq"
)

type AppConfig struct {
    Server   ServerConfig `yaml:"server"`
    Database string       `yaml:"database" env:"DATABASE_URL"`
}

type ServerConfig struct {
    Port string `yaml:"port" default:":8080"`
}

func main() {
    // Load configuration
    cfg, err := config.Load[AppConfig]("config.yaml")
    if err != nil {
        panic(err)
    }

    // Create logger
    log := logger.New(logger.Config{
        Level:  logger.LevelInfo,
        Output: os.Stdout,
    })

    // Create application
    app, err := server.NewApplication(
        server.WithPort(cfg.Server.Port),
        server.WithLogger(log),
        server.WithCORS(true),
        server.WithRecovery(true),
        server.WithLogging(true),
    )
    if err != nil {
        log.Error("failed to create app", "error", err)
        os.Exit(1)
    }

    // Register database dependency
    app.RegisterDependency("database",
        func() (interface{}, error) {
            return sql.Open("postgres", cfg.Database)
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
        r.Get("/users/{id}", getUserHandler(app))
    })

    // Start server
    go func() {
        log.Info("starting server...")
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

        rows, err := db.Query("SELECT id, name FROM users")
        if err != nil {
            app.Logger().Error("query failed", "error", err)
            http.Error(w, "Internal error", 500)
            return
        }
        defer rows.Close()

        // ... serialize and return users
        w.Write([]byte("User list"))
    }
}

func createUserHandler(app *server.Application) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // ... create user
        w.Write([]byte("User created"))
    }
}

func getUserHandler(app *server.Application) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        userID := chi.URLParam(r, "id")
        // ... get user by ID
        w.Write([]byte("User: " + userID))
    }
}
```

---

## Next Steps

**Learn More**:
- [Full API Documentation](./contracts/public-api.md)
- [Data Model](./data-model.md)
- [Implementation Plan](./plan.md)

**Examples**:
- `examples/chi-app/` - Working example application
- Core library package documentation in `pkg/*/README.md`

**Best Practices**:
- Keep handlers small and focused
- Use dependency injection for external services
- Always implement graceful shutdown
- Enable recovery middleware in production
- Use structured logging for observability
- Test handlers in isolation (dependency mocking)

---

## Troubleshooting

### "Port already in use"

Error: `failed to start server: listen tcp :8080: bind: address already in use`

**Solution**: Change port or stop the process using that port:
```bash
# Find process using port 8080
lsof -i :8080

# Kill process
kill -9 <PID>

# Or use a different port
app, _ := server.NewApplication(server.WithPort(":9000"))
```

### "Route conflict"

Error: `route conflict: GET /users already registered`

**Solution**: Check for duplicate route registrations:
```go
// DON'T
app.Get("/users", handler1)
app.Get("/users", handler2)  // Error!

// DO
app.Get("/users", handler1)
app.Get("/users/{id}", handler2)  // Different pattern, OK
```

### "Dependencies locked after Start()"

Error: `dependencies locked after Start()`

**Solution**: Register all dependencies BEFORE calling Start():
```go
// DON'T
app.Start()
app.RegisterDependency("db", ...)  // Error!

// DO
app.RegisterDependency("db", ...)
app.Start()  // OK
```

### "Dependency failed to initialize"

Error: `dependency 'database' failed to initialize: connection refused`

**Solution**: Check connection string and ensure service is running:
```go
// Verify DATABASE_URL is set
fmt.Println(os.Getenv("DATABASE_URL"))

// Test connection manually
db, err := sql.Open("postgres", connStr)
if err != nil {
    fmt.Println("Connection error:", err)
}
```

---

## Performance Tips

1. **Minimize middleware**: Only enable middleware you need
   ```go
   server.WithLogging(false)   // Disable if not needed
   server.WithTracing(false)   // Disable in non-distributed systems
   ```

2. **Connection pooling**: Configure database connection pools
   ```go
   db.SetMaxOpenConns(25)
   db.SetMaxIdleConns(5)
   db.SetConnMaxLifetime(5 * time.Minute)
   ```

3. **Handler optimization**: Avoid blocking operations in handlers
   ```go
   // DON'T block main handler
   func handler(w http.ResponseWriter, r *http.Request) {
       time.Sleep(10 * time.Second)  // Blocks!
   }

   // DO use goroutines for async work
   func handler(w http.ResponseWriter, r *http.Request) {
       go processAsync()  // Non-blocking
       w.Write([]byte("Accepted"))
   }
   ```

---

## Summary

You've learned how to:
- ✅ Create an application with `NewApplication()`
- ✅ Configure port, timeouts, and middleware
- ✅ Register routes and route groups
- ✅ Inject dependencies with lifecycle management
- ✅ Implement graceful shutdown

**Time to first working app**: Under 20 lines of code, ~5 minutes!

**Next**: Explore the [Full API Documentation](./contracts/public-api.md) for advanced features.
