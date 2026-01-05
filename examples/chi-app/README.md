# Chi App Builder Examples

This directory contains example applications demonstrating the Chi App Builder features.

## Examples

### 1. Minimal Example (`main.go`)

A simple example showing the basics of creating and running a Chi application.

**Features demonstrated:**
- User Story 1: Application Initialization with defaults
- User Story 2: Basic route registration
- User Story 4: Application lifecycle (Start/Shutdown)

**Run it:**
```bash
go run main.go
```

**Try it:**
```bash
curl http://localhost:8080/
curl http://localhost:8080/health
```

### 2. Advanced Example (`advanced.go`)

A comprehensive example showing all Chi App Builder features.

**Features demonstrated:**
- User Story 1: Custom configuration (port, timeouts, middleware)
- User Story 2: Route groups and multiple HTTP methods
- User Story 3: All middleware (logging, recovery, CORS, tracing)
- User Story 4: Graceful lifecycle management
- User Story 5: Dependency injection with database and cache

**Run it:**
```bash
go run advanced.go
```

**Try it:**
```bash
# Get welcome message
curl http://localhost:8080/

# Health check
curl http://localhost:8080/health

# Get user from database
curl http://localhost:8080/api/v1/users/1

# Create user (writes to database and cache)
curl -X POST http://localhost:8080/api/v1/users

# Check cache stats
curl http://localhost:8080/api/v1/cache/stats

# Admin stats
curl http://localhost:8080/admin/stats
```

### 3. Configuration Example (`config.yaml`)

A complete configuration file showing all available options.

**Features:**
- Server configuration (port, timeouts)
- Middleware toggles (recovery, logging, tracing, CORS)
- CORS configuration (origins, methods, headers)
- Logging configuration
- Application metadata

**Use it in your application:**

See the comments in `config.yaml` for a complete example of how to parse and use the configuration.

## Building

Build the minimal example:
```bash
go build -o chi-app-minimal main.go
./chi-app-minimal
```

Build the advanced example:
```bash
go build -o chi-app-advanced advanced.go
./chi-app-advanced
```

## Project Structure

```
examples/chi-app/
├── README.md          # This file
├── main.go           # Minimal example (User Story 1)
├── advanced.go       # Advanced example (All User Stories)
└── config.yaml       # Configuration example
```

## Next Steps

1. **Start with the minimal example** to understand the basics
2. **Explore the advanced example** to see all features in action
3. **Copy config.yaml** to your project and customize it
4. **Read the documentation** at `docs/app-builder.md` for detailed guides

## Key Concepts

### Application Initialization
```go
app, err := server.NewApplication(
    server.WithPort(":8080"),
    server.WithRecovery(true),
    server.WithLogging(true),
)
```

### Route Registration
```go
app.Get("/users", handleGetUsers)
app.Post("/users", handleCreateUser)

app.Group("/api/v1", func(r server.Router) {
    r.Get("/products", handleGetProducts)
})
```

### Dependency Injection
```go
app.RegisterDependency("database", func() (interface{}, error) {
    return connectToDatabase()
}, func() error {
    return closeDatabase()
})

// In handlers
db, _ := app.GetDependency("database")
```

### Lifecycle Management
```go
app.Start()  // Initializes dependencies and starts server

// ... application runs ...

ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
app.Shutdown(ctx)  // Graceful shutdown, cleans up dependencies
```

## Troubleshooting

**Port already in use:**
```
Failed to start server: listen tcp :8080: bind: address already in use
```
Solution: Change the port using `server.WithPort(":8081")` or kill the process using port 8080.

**Dependency not found:**
```
dependency 'database': not found
```
Solution: Ensure dependencies are registered before calling `app.Start()`.

**Routes locked after Start:**
```
routes locked after Start()
```
Solution: Register all routes before calling `app.Start()`.

## Support

For more information, see:
- Main documentation: `docs/app-builder.md`
- Package documentation: `pkg/server/README.md`
- API reference: `pkg/server/doc.go`
