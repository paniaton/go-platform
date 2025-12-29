# Server Package

Package server provides an HTTP server with graceful shutdown, middleware support, and integration with the platform's logger, errors, and httputils packages.

The server builds on Go's standard [http.Server] with additional features:

- Graceful shutdown with context support
- Automatic health check endpoint
- Built-in middleware (CORS, Recovery, Logging)
- TLS support
- Structured logging integration

## Basic Usage

Create and start a server:

```go
log := logger.New(logger.Config{Level: logger.LevelInfo})

srv := server.New(server.Config{
    Port: 8080,
}, log)

srv.Handle("GET /users", usersHandler)
srv.Handle("POST /users", createUserHandler)

if err := srv.Start(); err != nil {
    log.Error("server failed", "error", err)
}
```

## Graceful Shutdown

The server supports graceful shutdown with a timeout:

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

if err := srv.Shutdown(ctx); err != nil {
    log.Error("shutdown failed", "error", err)
}
```

## Middleware

Enable built-in middleware via configuration:

```go
srv := server.New(server.Config{
    Port:           8080,
    EnableCORS:     true,
    EnableRecovery: true,
    ReadTimeout:    10 * time.Second,
    WriteTimeout:   10 * time.Second,
}, log)
```

## TLS Support

Enable HTTPS with certificate files:

```go
srv := server.New(server.Config{
    Port:     8443,
    CertFile: "/path/to/cert.pem",
    KeyFile:  "/path/to/key.pem",
}, log)
```

## Health Check

A health check endpoint is automatically registered at `/health`:

```bash
$ curl http://localhost:8080/health
{"status":"ok","timestamp":"2024-01-15T10:30:00Z"}
```

## Custom Handler

Use your own [http.Handler] if needed:

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /custom", customHandler)
srv.SetHandler(mux)
```

## Integration Example

Full example using all platform packages:

```go
// Load configuration
cfg, _ := config.Load[AppConfig]("config.yaml")

// Create logger
log := logger.New(logger.Config{
    Level: logger.LevelInfo,
})

// Create server
srv := server.New(server.Config{
    Port:           cfg.Server.Port,
    EnableCORS:     true,
    EnableRecovery: true,
}, log)

// Register routes
srv.Handle("GET /users", handleGetUsers(log))
srv.Handle("POST /users", handleCreateUser(log))

// Graceful shutdown
go func() {
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
    <-sigChan

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    srv.Shutdown(ctx)
}()

// Start server
log.Info("starting server", "port", cfg.Server.Port)
if err := srv.Start(); err != nil && err != http.ErrServerClosed {
    log.Error("server failed", "error", err)
}
```
