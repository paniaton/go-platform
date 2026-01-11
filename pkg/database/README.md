# Database Package

A production-ready Go package providing PostgreSQL and Redis connection management with connection pooling, health checks, and helper functions.

## Features

### PostgreSQL Support
- **Connection Pooling**: Efficient connection management with pgx/v5 and pgxpool
- **Configuration Management**: Struct-based configuration with validation and environment variable support
- **Health Checks**: Built-in health check functions for monitoring
- **SSL/TLS Support**: Multiple SSL modes (disable, require, verify-ca, verify-full)
- **Credential Security**: Automatic password masking in logs and string representations
- **Transaction Helpers**: Simplified transaction management with automatic rollback

### Redis Support
- **Connection Management**: Reliable Redis client with go-redis/v9
- **Automatic Reconnection**: Built-in exponential backoff retry logic
- **Connection Pooling**: Configurable connection pool with health monitoring
- **Health Checks**: PING-based health verification
- **TTL Support**: Full support for key expiration and TTL operations

### Helper Functions
- **Transaction Management**: `WithTransaction` for automatic commit/rollback
- **Bulk Operations**: Efficient bulk insert using PostgreSQL COPY protocol
- **Error Enrichment**: Context-aware error messages for better debugging
- **Retry Logic**: `RetryWithBackoff` for handling transient failures
- **Pool Validation**: Connection pool health validation

## Installation

```bash
go get github.com/yourorg/go-platform/pkg/database
```

## Quick Start

### PostgreSQL

```go
package main

import (
    "context"
    "log"

    "github.com/yourorg/go-platform/pkg/database"
)

func main() {
    ctx := context.Background()

    // Create configuration
    config := &database.PostgresConfig{
        Host:     "localhost",
        Port:     5432,
        Database: "myapp",
        User:     "postgres",
        Password: "secret",
        SSLMode:  "require",
    }

    // Create connection pool
    pool, err := database.NewPostgresPool(ctx, config)
    if err != nil {
        log.Fatal(err)
    }
    defer pool.Close()

    // Use the pool
    var count int
    err = pool.Pool().QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&count)
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("User count: %d", count)
}
```

### Redis

```go
package main

import (
    "context"
    "log"
    "time"

    "github.com/yourorg/go-platform/pkg/database"
)

func main() {
    ctx := context.Background()

    // Create configuration
    config := &database.RedisConfig{
        Host:     "localhost",
        Port:     6379,
        Password: "secret",
        DB:       0,
    }

    // Create Redis client
    client, err := database.NewRedisClient(config)
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // Use the client
    err = client.Client().Set(ctx, "key", "value", 10*time.Minute).Err()
    if err != nil {
        log.Fatal(err)
    }

    val, err := client.Client().Get(ctx, "key").Result()
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("Value: %s", val)
}
```

## Configuration

### PostgreSQL Configuration

The `PostgresConfig` struct supports the following fields:

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `Host` | string | Yes | - | PostgreSQL server hostname |
| `Port` | int | Yes | 5432 | PostgreSQL server port |
| `Database` | string | Yes | - | Database name |
| `User` | string | Yes | - | Database user |
| `Password` | string | Yes | - | Database password (masked in logs) |
| `SSLMode` | string | No | "require" | SSL mode (disable, require, verify-ca, verify-full) |
| `MinConns` | int32 | No | 2 | Minimum pool connections |
| `MaxConns` | int32 | No | 25 | Maximum pool connections |
| `MaxConnIdleTime` | time.Duration | No | 30m | Maximum connection idle time |
| `MaxConnLifetime` | time.Duration | No | 1h | Maximum connection lifetime |

### Redis Configuration

The `RedisConfig` struct supports the following fields:

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `Host` | string | Yes | - | Redis server hostname |
| `Port` | int | Yes | 6379 | Redis server port |
| `Password` | string | No | "" | Redis password (masked in logs) |
| `DB` | int | No | 0 | Redis database number |
| `DialTimeout` | time.Duration | No | 5s | Connection timeout |
| `ReadTimeout` | time.Duration | No | 3s | Read operation timeout |
| `WriteTimeout` | time.Duration | No | 3s | Write operation timeout |
| `MaxRetries` | int | No | 3 | Maximum retry attempts |
| `PoolSize` | int | No | 10 | Connection pool size |

## Advanced Usage

### Transaction Management

Use `WithTransaction` for automatic commit/rollback:

```go
err := database.WithTransaction(ctx, pool.Pool(), func(tx pgx.Tx) error {
    // Insert user
    _, err := tx.Exec(ctx, "INSERT INTO users (name) VALUES ($1)", "Alice")
    if err != nil {
        return err // Transaction will be rolled back
    }

    // Insert audit log
    _, err = tx.Exec(ctx, "INSERT INTO audit_log (action) VALUES ($1)", "user_created")
    return err // Transaction will be committed if nil
})
```

### Bulk Insert

Use `BulkInsert` for efficient bulk operations:

```go
columns := []string{"name", "email", "age"}
data := [][]interface{}{
    {"Alice", "alice@example.com", 30},
    {"Bob", "bob@example.com", 25},
    {"Charlie", "charlie@example.com", 35},
}

err := database.BulkInsert(ctx, pool.Pool(), "users", columns, data)
```

### Health Checks

Implement health check endpoints:

```go
func healthHandler(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
    defer cancel()

    // Check PostgreSQL
    if err := database.PostgresHealth(ctx, pool.Pool()); err != nil {
        http.Error(w, "PostgreSQL unhealthy", http.StatusServiceUnavailable)
        return
    }

    // Check Redis
    if err := database.RedisHealth(ctx, redisClient.Client()); err != nil {
        http.Error(w, "Redis unhealthy", http.StatusServiceUnavailable)
        return
    }

    w.WriteHeader(http.StatusOK)
    w.Write([]byte("OK"))
}
```

### Error Handling

Enrich errors with context:

```go
err := pool.Pool().QueryRow(ctx, query).Scan(&result)
if err != nil {
    return database.EnrichError(err, "SELECT", "fetching user by ID")
}
```

### Retry with Backoff

Handle transient failures:

```go
err := database.RetryWithBackoff(ctx, 3, 100*time.Millisecond, func() error {
    return pool.Pool().Ping(ctx)
})
```

## Connection Pool Monitoring

Monitor connection pool statistics:

```go
stats := pool.Stats()

log.Printf("Connection utilization: %.2f%%", stats.ConnectionUtilization()*100)
log.Printf("Idle percentage: %.2f%%", stats.IdlePercentage()*100)
log.Printf("Health status: %s", stats.HealthStatus())
```

## Error Handling

The package defines sentinel errors for common failure scenarios:

- `ErrInvalidPostgresConfig` - PostgreSQL configuration is invalid
- `ErrPostgresConnectionFailed` - Failed to connect to PostgreSQL
- `ErrPostgresHealthCheckFailed` - PostgreSQL health check failed
- `ErrInvalidRedisConfig` - Redis configuration is invalid
- `ErrRedisConnectionFailed` - Failed to connect to Redis
- `ErrRedisHealthCheckFailed` - Redis health check failed
- `ErrTransactionFailed` - Transaction operation failed
- `ErrBulkInsertFailed` - Bulk insert operation failed

Use `errors.Is()` to check for specific errors:

```go
if errors.Is(err, database.ErrPostgresConnectionFailed) {
    // Handle connection failure
}
```

## Best Practices

1. **Always close connections**: Use `defer pool.Close()` or `defer client.Close()`
2. **Use context timeouts**: Set reasonable timeouts for all operations
3. **Monitor pool health**: Use `PoolStats` to monitor connection pool utilization
4. **Handle errors properly**: Use `errors.Is()` to check sentinel errors
5. **Use transactions**: Wrap related operations in `WithTransaction`
6. **Bulk operations**: Use `BulkInsert` for large datasets (100+ rows)
7. **Health checks**: Implement health check endpoints for monitoring
8. **Credential security**: Never log raw configurations (passwords are auto-masked)

## Testing

The package includes comprehensive test coverage:

```bash
# Run unit tests
go test -short ./pkg/database

# Run integration tests (requires Docker)
go test ./pkg/database

# Run with race detector
go test -race ./pkg/database

# Check coverage
go test -cover ./pkg/database
```

## Performance

- **Connection Pooling**: Reuses connections efficiently
- **Bulk Insert**: Uses PostgreSQL COPY protocol for optimal performance
- **Prepared Statements**: pgx automatically prepares statements
- **Context-Aware**: All operations respect context cancellation and timeouts

## Dependencies

- [jackc/pgx/v5](https://github.com/jackc/pgx) - PostgreSQL driver and connection pool
- [redis/go-redis/v9](https://github.com/redis/go-redis) - Redis client
- [testcontainers-go](https://github.com/testcontainers/testcontainers-go) - Integration testing (dev dependency)

## License

See the main repository LICENSE file.

## Contributing

See the main repository CONTRIBUTING.md file.
