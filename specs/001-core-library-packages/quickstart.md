# Quickstart Guide: Core Library Packages

**Date**: 2025-12-24
**Audience**: Developers integrating the core library packages
**Prerequisites**: Go 1.24+ installed

---

## Installation

```bash
# Initialize your Go module (if not already done)
go mod init your-app

# Add dependency (once published)
go get github.com/yourorg/go-platform@latest

# Or for local development, use replace directive in go.mod:
# replace github.com/yourorg/go-platform => ../go-platform
```

---

## Quick Example: Full Stack Server

Create a simple HTTP server using all five packages:

### 1. Define Configuration (config.yaml)

```yaml
server:
  port: 8080
  read_timeout: 30s
  write_timeout: 30s

logging:
  level: info
  add_source: true
```

### 2. Create Main Application

```go
package main

import (
    "context"
    "net/http"
    "time"

    "github.com/yourorg/go-platform/pkg/config"
    "github.com/yourorg/go-platform/pkg/errors"
    "github.com/yourorg/go-platform/pkg/httputils"
    "github.com/yourorg/go-platform/pkg/logger"
    "github.com/yourorg/go-platform/pkg/server"
)

// AppConfig defines application configuration
type AppConfig struct {
    Server  ServerConfig  `yaml:"server"`
    Logging LoggerConfig  `yaml:"logging"`
}

type ServerConfig struct {
    Port         int           `yaml:"port" env:"PORT" default:"8080"`
    ReadTimeout  time.Duration `yaml:"read_timeout" default:"30s"`
    WriteTimeout time.Duration `yaml:"write_timeout" default:"30s"`
}

type LoggerConfig struct {
    Level     string `yaml:"level" env:"LOG_LEVEL" default:"info"`
    AddSource bool   `yaml:"add_source" default:"false"`
}

func main() {
    // 1. Load configuration
    cfg, err := config.Load[AppConfig]("config.yaml")
    if err != nil {
        panic("failed to load config: " + err.Error())
    }

    // 2. Create logger
    log := logger.New(logger.Config{
        Level:     parseLevel(cfg.Logging.Level),
        Output:    os.Stdout,
        AddSource: cfg.Logging.AddSource,
    })

    log.Info("application starting", "config_loaded", true)

    // 3. Create server
    srv := server.New(server.Config{
        Port:         cfg.Server.Port,
        ReadTimeout:  cfg.Server.ReadTimeout,
        WriteTimeout: cfg.Server.WriteTimeout,
    }, log)

    // 4. Register routes
    srv.HandleFunc("/api/hello", helloHandler(log))
    srv.HandleFunc("/api/users", usersHandler(log))

    // 5. Enable observability
    srv.EnableHealthCheck("/health")
    srv.AddHealthCheck("app", func(ctx context.Context) error {
        return nil // Always healthy for this example
    })
    srv.EnableMetrics("/metrics")

    // 6. Start server with graceful shutdown
    log.Info("server starting", "port", cfg.Server.Port)
    go func() {
        if err := srv.Start(); err != nil {
            log.Error("server failed", "error", err)
        }
    }()

    // 7. Wait for shutdown signal
    <-srv.WaitForShutdown()
    log.Info("server stopped gracefully")
}

// helloHandler demonstrates basic response
func helloHandler(log *logger.Logger) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        ctx := logger.WithCorrelationID(r.Context(), generateRequestID())
        reqLog := log.WithContext(ctx)

        reqLog.Info("handling hello request", "method", r.Method, "path", r.URL.Path)

        response := map[string]string{
            "message": "Hello, World!",
            "time":    time.Now().Format(time.RFC3339),
        }

        httputils.WriteJSON(w, http.StatusOK, response)
    }
}

// usersHandler demonstrates error handling
func usersHandler(log *logger.Logger) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        ctx := logger.WithCorrelationID(r.Context(), generateRequestID())
        reqLog := log.WithContext(ctx)

        reqLog.Info("handling users request")

        // Simulate an error
        err := errors.New("user not found",
            errors.WithField("user_id", "123"),
            errors.WithField("operation", "fetch"),
        )

        if err != nil {
            reqLog.Error("request failed", "error", err)

            problem := httputils.NewProblem(
                http.StatusNotFound,
                "User Not Found",
                "user-not-found",
            ).WithDetail("The requested user does not exist").
                WithInstance(r.URL.Path)

            httputils.WriteProblem(w, problem)
            return
        }

        // Success response would go here
    }
}

func parseLevel(level string) logger.Level {
    switch level {
    case "debug":
        return logger.LevelDebug
    case "info":
        return logger.LevelInfo
    case "warn":
        return logger.LevelWarn
    case "error":
        return logger.LevelError
    default:
        return logger.LevelInfo
    }
}

func generateRequestID() string {
    return fmt.Sprintf("req-%d", time.Now().UnixNano())
}
```

### 3. Run the Application

```bash
# Run the server
go run main.go

# In another terminal, test the endpoints:

# Test hello endpoint
curl http://localhost:8080/api/hello

# Test users endpoint (returns error)
curl http://localhost:8080/api/users

# Check health
curl http://localhost:8080/health

# Check metrics
curl http://localhost:8080/metrics
```

---

## Package-by-Package Examples

### Config Package Only

```go
package main

import (
    "fmt"
    "time"
    "github.com/yourorg/go-platform/pkg/config"
)

type DatabaseConfig struct {
    Host     string        `yaml:"host" env:"DB_HOST" default:"localhost"`
    Port     int           `yaml:"port" env:"DB_PORT" default:"5432"`
    User     string        `yaml:"user" env:"DB_USER"`
    Password string        `yaml:"password" env:"DB_PASSWORD"`
    Timeout  time.Duration `yaml:"timeout" default:"5s"`
}

func main() {
    cfg, err := config.Load[DatabaseConfig]("db-config.yaml")
    if err != nil {
        panic(err)
    }

    fmt.Printf("Connecting to %s:%d\n", cfg.Host, cfg.Port)
}
```

### Logger Package Only

```go
package main

import (
    "os"
    "github.com/yourorg/go-platform/pkg/logger"
)

func main() {
    log := logger.New(logger.Config{
        Level:  logger.LevelInfo,
        Output: os.Stdout,
    })

    log.Info("application started")
    log.Debug("this won't appear (level is Info)")
    log.Warn("this is a warning", "component", "main")
    log.Error("this is an error", "error_code", 500)

    // With context fields
    reqLog := log.With("request_id", "abc-123", "user_id", "456")
    reqLog.Info("processing request")
}
```

### Errors Package Only

```go
package main

import (
    "fmt"
    "github.com/yourorg/go-platform/pkg/errors"
)

func main() {
    // Create base error
    err := doSomething()
    if err != nil {
        // Wrap with context
        wrapped := errors.Wrap(err, "operation failed",
            errors.WithField("operation", "fetch_user"),
            errors.WithField("user_id", "123"),
        )

        fmt.Println("Error:", wrapped)
    }

    // Create new error
    err2 := errors.New("validation failed",
        errors.WithField("field", "email"),
        errors.WithField("value", "invalid"),
    )

    // Type checking
    if errors.Is(err2, errors.ErrInvalidInput) {
        fmt.Println("It's an invalid input error")
    }

    // Combine errors
    combined := errors.Join(err, err2)
    fmt.Println("Combined:", combined)
}

func doSomething() error {
    return fmt.Errorf("database connection failed")
}
```

### HTTP Utils Package Only

```go
package main

import (
    "net/http"
    "github.com/yourorg/go-platform/pkg/httputils"
    "github.com/yourorg/go-platform/pkg/logger"
)

func main() {
    log := logger.New(logger.Config{Level: logger.LevelInfo})

    // Create handler with middleware
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Parse JSON request
        var req UserRequest
        user, err := httputils.ParseJSON[UserRequest](r, 1024*1024)
        if err != nil {
            problem := httputils.NewProblem(
                http.StatusBadRequest,
                "Invalid Request",
                "validation-error",
            ).WithDetail(err.Error())
            httputils.WriteProblem(w, problem)
            return
        }

        // Process and respond
        httputils.WriteJSON(w, http.StatusOK, user)
    })

    // Wrap with middleware
    wrapped := httputils.Chain(handler,
        httputils.Logging(log),
        httputils.Recovery(log),
        httputils.Timeout(30*time.Second),
    )

    http.ListenAndServe(":8080", wrapped)
}
```

### Server Package Only

```go
package main

import (
    "context"
    "net/http"
    "time"
    "github.com/yourorg/go-platform/pkg/server"
    "github.com/yourorg/go-platform/pkg/logger"
)

func main() {
    log := logger.New(logger.Config{Level: logger.LevelInfo})

    srv := server.New(server.Config{
        Port:         8080,
        ReadTimeout:  30 * time.Second,
        WriteTimeout: 30 * time.Second,
    }, log)

    srv.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Hello, World!"))
    })

    srv.EnableHealthCheck("/health")
    srv.EnableMetrics("/metrics")

    go srv.Start()
    <-srv.WaitForShutdown()
}
```

---

## Testing Your Integration

### Unit Test Example

```go
package main

import (
    "testing"
    "github.com/yourorg/go-platform/pkg/config"
)

func TestConfigLoad(t *testing.T) {
    type TestConfig struct {
        Port int `yaml:"port" default:"8080"`
    }

    tests := []struct {
        name    string
        yaml    string
        want    int
        wantErr bool
    }{
        {"default port", "", 8080, false},
        {"custom port", "port: 9090", 9090, false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Create temp config file
            f := createTempYAML(t, tt.yaml)
            defer os.Remove(f)

            cfg, err := config.Load[TestConfig](f)
            if (err != nil) != tt.wantErr {
                t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
            }
            if cfg.Port != tt.want {
                t.Errorf("Port = %v, want %v", cfg.Port, tt.want)
            }
        })
    }
}
```

### Integration Test Example

```go
package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/yourorg/go-platform/pkg/httputils"
    "github.com/yourorg/go-platform/pkg/logger"
)

func TestServerIntegration(t *testing.T) {
    log := logger.New(logger.Config{Level: logger.LevelInfo})

    handler := httputils.Chain(
        http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            httputils.WriteJSON(w, http.StatusOK, map[string]string{
                "status": "ok",
            })
        }),
        httputils.Logging(log),
        httputils.Recovery(log),
    )

    req := httptest.NewRequest("GET", "/test", nil)
    w := httptest.NewRecorder()

    handler.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Errorf("Status = %v, want %v", w.Code, http.StatusOK)
    }
}
```

---

## Next Steps

1. **Read Package Documentation**: See `docs/` directory for detailed guides on each package
2. **Explore Examples**: Check `examples/` directory for more comprehensive examples
3. **Review API Contracts**: See `contracts/api-contracts.md` for complete API reference
4. **Follow TDD**: Write tests before implementing your features
5. **Check Constitution**: Ensure your code follows project principles in `.specify/memory/constitution.md`

---

## Common Patterns

### Dependency Injection

```go
type App struct {
    config *Config
    logger *logger.Logger
    server *server.Server
}

func NewApp(configPath string) (*App, error) {
    cfg, err := config.Load[Config](configPath)
    if err != nil {
        return nil, err
    }

    log := logger.New(cfg.Logging)

    srv := server.New(cfg.Server, log)

    return &App{
        config: &cfg,
        logger: log,
        server: srv,
    }, nil
}
```

### Error Handling Chain

```go
func (a *App) ProcessRequest(ctx context.Context, req Request) error {
    // Low-level operation
    data, err := a.fetchData(ctx, req.ID)
    if err != nil {
        return errors.Wrap(err, "failed to fetch data",
            errors.WithField("request_id", req.ID),
        )
    }

    // Mid-level processing
    result, err := a.processData(ctx, data)
    if err != nil {
        return errors.Wrap(err, "failed to process data",
            errors.WithField("data_size", len(data)),
        )
    }

    // High-level response
    return a.sendResponse(ctx, result)
}
```

### Contextual Logging

```go
func (a *App) HandleRequest(w http.ResponseWriter, r *http.Request) {
    // Create request-scoped context and logger
    ctx := logger.WithCorrelationID(r.Context(), generateID())
    reqLog := a.logger.WithContext(ctx).With(
        "method", r.Method,
        "path", r.URL.Path,
        "remote_addr", r.RemoteAddr,
    )

    reqLog.Info("request started")
    defer reqLog.Info("request completed")

    // Pass context through call chain
    err := a.ProcessRequest(ctx, parseRequest(r))
    if err != nil {
        reqLog.Error("request failed", "error", err)
        // ... handle error
    }
}
```

---

## Troubleshooting

### Configuration Not Loading

**Problem**: `config.Load()` returns error
**Solution**: Check YAML syntax, ensure file exists, verify struct tags match YAML keys

### Logs Not Appearing

**Problem**: Debug logs not showing
**Solution**: Check log level configuration (must be LevelDebug to see debug logs)

### Metrics Endpoint 404

**Problem**: `/metrics` returns 404
**Solution**: Call `srv.EnableMetrics("/metrics")` before starting server

### Graceful Shutdown Not Working

**Problem**: Server doesn't shut down cleanly
**Solution**: Ensure you're using `srv.WaitForShutdown()` and not blocking the main goroutine

---

## Performance Tips

1. **Reuse loggers**: Create logger once, share across handlers
2. **Configure timeouts**: Always set read/write timeouts on server
3. **Buffer I/O**: Logger uses buffered I/O internally, don't wrap again
4. **Limit request size**: Use `ParseJSON` with reasonable maxBytes
5. **Profile in production**: Enable pprof endpoints in non-production builds

---

## Support

- **Documentation**: `docs/` directory
- **Examples**: `examples/` directory
- **Issues**: GitHub issues
- **Contributing**: See CONTRIBUTING.md
