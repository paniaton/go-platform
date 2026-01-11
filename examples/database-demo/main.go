package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yourorg/go-platform/pkg/database"
)

func main() {
	fmt.Println("=== Database Package Demo ===\n")

	// Demonstrate PostgreSQL
	if err := postgresDemo(); err != nil {
		log.Printf("PostgreSQL demo error: %v", err)
	}

	// Demonstrate Redis
	if err := redisDemo(); err != nil {
		log.Printf("Redis demo error: %v", err)
	}

	// Demonstrate helper functions
	if err := helpersDemo(); err != nil {
		log.Printf("Helpers demo error: %v", err)
	}
}

func postgresDemo() error {
	fmt.Println("1. PostgreSQL Connection Demo")
	fmt.Println("==============================")

	ctx := context.Background()

	// Create PostgreSQL configuration
	config := &database.PostgresConfig{
		Host:            "localhost",
		Port:            5432,
		Database:        "demo",
		User:            "postgres",
		Password:        "postgres",
		SSLMode:         "disable",
		MinConns:        2,
		MaxConns:        10,
		MaxConnIdleTime: 10 * time.Minute,
		MaxConnLifetime: 30 * time.Minute,
	}

	// Validate configuration
	fmt.Println("\nValidating PostgreSQL configuration...")
	if err := config.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	fmt.Println("✓ Configuration valid")

	// Show masked credentials
	fmt.Printf("  Config: %s\n", config.String())

	// Create connection pool
	fmt.Println("\nCreating connection pool...")
	pool, err := database.NewPostgresPool(ctx, config)
	if err != nil {
		return fmt.Errorf("failed to create pool: %w", err)
	}
	defer pool.Close()
	fmt.Println("✓ Connection pool created")

	// Health check
	fmt.Println("\nPerforming health check...")
	healthCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := database.PostgresHealth(healthCtx, pool.Pool()); err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	fmt.Println("✓ PostgreSQL is healthy")

	// Display pool statistics
	stats := pool.Stats()
	fmt.Println("\nConnection Pool Statistics:")
	fmt.Printf("  Total Connections: %d\n", stats.TotalConns)
	fmt.Printf("  Acquired Connections: %d\n", stats.AcquiredConns)
	fmt.Printf("  Idle Connections: %d\n", stats.IdleConns)
	fmt.Printf("  Connection Utilization: %.2f%%\n", stats.ConnectionUtilization()*100)
	fmt.Printf("  Health Status: %s\n", stats.HealthStatus())

	fmt.Println("\n✓ PostgreSQL demo completed\n")
	return nil
}

func redisDemo() error {
	fmt.Println("2. Redis Connection Demo")
	fmt.Println("========================")

	ctx := context.Background()

	// Create Redis configuration
	config := &database.RedisConfig{
		Host:         "localhost",
		Port:         6379,
		Password:     "", // No password for local demo
		DB:           0,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		MaxRetries:   3,
		PoolSize:     10,
	}

	// Validate configuration
	fmt.Println("\nValidating Redis configuration...")
	if err := config.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	fmt.Println("✓ Configuration valid")

	// Show masked credentials
	fmt.Printf("  Config: %s\n", config.String())

	// Create Redis client
	fmt.Println("\nCreating Redis client...")
	client, err := database.NewRedisClient(config)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Close()
	fmt.Println("✓ Redis client created")

	// Health check
	fmt.Println("\nPerforming health check...")
	healthCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := database.RedisHealth(healthCtx, client.Client()); err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	fmt.Println("✓ Redis is healthy")

	// Demonstrate SET operation
	fmt.Println("\nSetting a key with TTL...")
	err = client.Client().Set(ctx, "demo:key", "Hello, Redis!", 1*time.Minute).Err()
	if err != nil {
		return fmt.Errorf("SET failed: %w", err)
	}
	fmt.Println("✓ Key set: demo:key = 'Hello, Redis!' (TTL: 1 minute)")

	// Demonstrate GET operation
	fmt.Println("\nGetting the key...")
	val, err := client.Client().Get(ctx, "demo:key").Result()
	if err != nil {
		return fmt.Errorf("GET failed: %w", err)
	}
	fmt.Printf("✓ Retrieved value: %s\n", val)

	// Demonstrate TTL check
	ttl, err := client.Client().TTL(ctx, "demo:key").Result()
	if err != nil {
		return fmt.Errorf("TTL check failed: %w", err)
	}
	fmt.Printf("✓ Remaining TTL: %s\n", ttl)

	fmt.Println("\n✓ Redis demo completed\n")
	return nil
}

func helpersDemo() error {
	fmt.Println("3. Helper Functions Demo")
	fmt.Println("========================")

	ctx := context.Background()

	// Create PostgreSQL pool for transaction demo
	config := &database.PostgresConfig{
		Host:     "localhost",
		Port:     5432,
		Database: "demo",
		User:     "postgres",
		Password: "postgres",
		SSLMode:  "disable",
	}

	pool, err := database.NewPostgresPool(ctx, config)
	if err != nil {
		return fmt.Errorf("failed to create pool: %w", err)
	}
	defer pool.Close()

	// Demonstrate WithTransaction
	fmt.Println("\nDemonstrating WithTransaction (simulation)...")
	err = database.WithTransaction(ctx, pool.Pool(), func(tx pgx.Tx) error {
		fmt.Println("  → Inside transaction")
		fmt.Println("  → Would execute: INSERT INTO demo_table ...")
		fmt.Println("  → Would execute: UPDATE related_table ...")

		// Simulating successful transaction
		// In real usage, you would execute actual queries here
		return nil
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}
	fmt.Println("✓ Transaction completed successfully")

	// Demonstrate EnrichError
	fmt.Println("\nDemonstrating EnrichError...")
	originalErr := fmt.Errorf("connection timeout")
	enrichedErr := database.EnrichError(originalErr, "SELECT", "fetching user by ID=123")
	fmt.Printf("  Original error: %v\n", originalErr)
	fmt.Printf("  Enriched error: %v\n", enrichedErr)
	fmt.Println("✓ Error enrichment demonstrated")

	// Demonstrate RetryWithBackoff
	fmt.Println("\nDemonstrating RetryWithBackoff...")
	attempts := 0
	err = database.RetryWithBackoff(ctx, 3, 100*time.Millisecond, func() error {
		attempts++
		fmt.Printf("  → Attempt %d\n", attempts)

		// Simulate a transient error that succeeds on 2nd attempt
		if attempts < 2 {
			return fmt.Errorf("transient error")
		}
		return nil
	})

	if err != nil {
		return fmt.Errorf("retry failed: %w", err)
	}
	fmt.Printf("✓ Operation succeeded after %d attempts\n", attempts)

	// Demonstrate ValidatePool
	fmt.Println("\nDemonstrating ValidatePool...")
	validateCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := database.ValidatePool(validateCtx, pool.Pool()); err != nil {
		return fmt.Errorf("pool validation failed: %w", err)
	}
	fmt.Println("✓ Connection pool validated successfully")

	fmt.Println("\n✓ Helpers demo completed\n")
	return nil
}
