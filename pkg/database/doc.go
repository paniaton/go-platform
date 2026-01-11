// Package database provides PostgreSQL and Redis connection management with
// connection pooling, health checks, and helper functions for Go applications.
//
// This package offers a unified interface for database connectivity following
// best practices for connection management, error handling, and observability.
//
// # PostgreSQL Connection Management
//
// The package uses pgx v5 for PostgreSQL connectivity with built-in connection
// pooling via pgxpool. Configure and initialize a connection pool:
//
//	config := &database.PostgresConfig{
//		Host:     "localhost",
//		Port:     5432,
//		Database: "mydb",
//		User:     "user",
//		Password: "secret",
//		SSLMode:  "require",
//		// Pool defaults: MinConns=2, MaxConns=25, IdleTime=30m, Lifetime=1h
//	}
//
//	pool, err := database.NewPostgresPool(context.Background(), config)
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer pool.Close()
//
// # Redis Connection Management
//
// The package uses go-redis v9 for Redis connectivity with automatic
// reconnection and exponential backoff. Configure and initialize a client:
//
//	config := &database.RedisConfig{
//		Host:     "localhost",
//		Port:     6379,
//		Password: "secret",
//		DB:       0,
//	}
//
//	client, err := database.NewRedisClient(config)
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer client.Close()
//
// # Health Checks
//
// Both PostgreSQL and Redis provide health check functions for monitoring:
//
//	// PostgreSQL health check
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//	if err := database.PostgresHealth(ctx, pool); err != nil {
//		log.Printf("PostgreSQL unhealthy: %v", err)
//	}
//
//	// Redis health check
//	if err := database.RedisHealth(ctx, client); err != nil {
//		log.Printf("Redis unhealthy: %v", err)
//	}
//
// # Configuration Integration
//
// Configuration structs are compatible with the platform's config package for
// loading from environment variables:
//
//	type AppConfig struct {
//		Database database.PostgresConfig `env:"DB"`
//		Cache    database.RedisConfig    `env:"REDIS"`
//	}
//
// # Helper Functions
//
// The package provides several helper functions to simplify common operations:
//
// Transaction management with automatic commit/rollback:
//
//	err := database.WithTransaction(ctx, pool, func(tx pgx.Tx) error {
//		_, err := tx.Exec(ctx, "INSERT INTO users (name) VALUES ($1)", "Alice")
//		return err // Automatic rollback on error, commit on success
//	})
//
// Bulk insert using PostgreSQL COPY protocol for optimal performance:
//
//	columns := []string{"name", "email", "age"}
//	data := [][]interface{}{
//		{"Alice", "alice@example.com", 30},
//		{"Bob", "bob@example.com", 25},
//	}
//	err := database.BulkInsert(ctx, pool, "users", columns, data)
//
// Error enrichment for better debugging:
//
//	err := database.EnrichError(err, "SELECT", "fetching user by ID")
//
// Retry with exponential backoff for transient failures:
//
//	err := database.RetryWithBackoff(ctx, 3, 100*time.Millisecond, func() error {
//		return pool.Ping(ctx)
//	})
//
// # Security
//
// - All sensitive credentials (passwords, connection strings) are masked in logs
// - SQL parameters are properly escaped to prevent injection attacks
// - Connection strings support SSL/TLS with configurable verification modes
//
// # Performance
//
// - Connection pooling reduces overhead of establishing new connections
// - Pool statistics are exposed for monitoring
// - Context-aware operations respect cancellation and timeouts
// - Automatic reconnection for Redis with exponential backoff
//
// For more examples, see examples/database-demo/
package database
