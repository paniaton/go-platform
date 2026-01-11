package database_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/yourorg/go-platform/pkg/database"
)

func TestPostgresPool_ConnectionLifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	// Setup PostgreSQL container
	pgContainer, err := SetupPostgres(ctx, t)
	if err != nil {
		t.Fatalf("Failed to setup postgres container: %v", err)
	}
	defer pgContainer.Terminate(ctx, t)

	// Test connection creation
	t.Run("create connection pool", func(t *testing.T) {
		pool, err := database.NewPostgresPool(ctx, pgContainer.Config)
		if err != nil {
			t.Fatalf("Failed to create connection pool: %v", err)
		}
		defer pool.Close()

		if pool == nil {
			t.Fatal("Expected non-nil pool")
		}

		if pool.Pool() == nil {
			t.Fatal("Expected non-nil underlying pgxpool")
		}
	})

	// Test query execution
	t.Run("execute simple query", func(t *testing.T) {
		pool, err := database.NewPostgresPool(ctx, pgContainer.Config)
		if err != nil {
			t.Fatalf("Failed to create connection pool: %v", err)
		}
		defer pool.Close()

		var result int
		err = pool.Pool().QueryRow(ctx, "SELECT 1").Scan(&result)
		if err != nil {
			t.Fatalf("Failed to execute SELECT 1: %v", err)
		}

		if result != 1 {
			t.Errorf("SELECT 1 returned %d, want 1", result)
		}
	})

	// Test connection with invalid credentials
	t.Run("invalid credentials", func(t *testing.T) {
		invalidConfig := *pgContainer.Config
		invalidConfig.Password = "wrongpassword"

		pool, err := database.NewPostgresPool(ctx, &invalidConfig)
		if err == nil {
			if pool != nil {
				pool.Close()
			}
			t.Fatal("Expected error with invalid credentials")
		}

		if pool != nil {
			t.Error("Pool should be nil when connection fails")
		}
	})

	// Test graceful shutdown
	t.Run("graceful close", func(t *testing.T) {
		pool, err := database.NewPostgresPool(ctx, pgContainer.Config)
		if err != nil {
			t.Fatalf("Failed to create connection pool: %v", err)
		}

		// Execute a query to establish a connection
		var result int
		err = pool.Pool().QueryRow(ctx, "SELECT 1").Scan(&result)
		if err != nil {
			t.Fatalf("Failed to execute query: %v", err)
		}

		// Close should not panic
		pool.Close()

		// Second close should also not panic (idempotent)
		pool.Close()
	})

	// Test connection after close
	t.Run("operations after close fail gracefully", func(t *testing.T) {
		pool, err := database.NewPostgresPool(ctx, pgContainer.Config)
		if err != nil {
			t.Fatalf("Failed to create connection pool: %v", err)
		}

		pool.Close()

		// Try to use the pool after closing
		var result int
		err = pool.Pool().QueryRow(ctx, "SELECT 1").Scan(&result)
		if err == nil {
			t.Error("Expected error when using closed pool")
		}
	})
}

func TestPostgresPool_ConcurrentAccess(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	// Setup PostgreSQL container
	pgContainer, err := SetupPostgres(ctx, t)
	if err != nil {
		t.Fatalf("Failed to setup postgres container: %v", err)
	}
	defer pgContainer.Terminate(ctx, t)

	// Create pool
	pool, err := database.NewPostgresPool(ctx, pgContainer.Config)
	if err != nil {
		t.Fatalf("Failed to create connection pool: %v", err)
	}
	defer pool.Close()

	// Test with 100 concurrent queries (requirement from spec)
	t.Run("100 concurrent queries", func(t *testing.T) {
		const numQueries = 100
		var wg sync.WaitGroup
		errors := make(chan error, numQueries)

		for i := 0; i < numQueries; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()

				queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				var result int
				err := pool.Pool().QueryRow(queryCtx, "SELECT $1", id).Scan(&result)
				if err != nil {
					errors <- err
					return
				}

				if result != id {
					errors <- err
				}
			}(i)
		}

		wg.Wait()
		close(errors)

		// Check for errors
		for err := range errors {
			t.Errorf("Concurrent query failed: %v", err)
		}
	})

	// Test connection pool doesn't exhaust under load
	t.Run("pool handles load without exhaustion", func(t *testing.T) {
		const numQueries = 50
		const batchSize = 10

		for batch := 0; batch < batchSize; batch++ {
			var wg sync.WaitGroup
			for i := 0; i < numQueries; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()

					queryCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
					defer cancel()

					var result int
					_ = pool.Pool().QueryRow(queryCtx, "SELECT 1").Scan(&result)
				}()
			}
			wg.Wait()
		}

		// Get stats and verify pool is healthy
		stats := pool.Stats()
		if stats.MaxConns == 0 {
			t.Error("Expected non-zero MaxConns in stats")
		}

		// Pool should not be exhausted (utilization < 100%)
		if stats.ConnectionUtilization() >= 1.0 {
			t.Errorf("Pool exhausted: utilization = %.2f", stats.ConnectionUtilization())
		}
	})

	// Test stats are updated correctly
	t.Run("stats reflect pool activity", func(t *testing.T) {
		// Execute some queries
		for i := 0; i < 10; i++ {
			var result int
			_ = pool.Pool().QueryRow(ctx, "SELECT 1").Scan(&result)
		}

		stats := pool.Stats()

		// After executing queries, we should have stats
		if stats.AcquireCount == 0 {
			t.Error("Expected non-zero AcquireCount after queries")
		}

		if stats.TotalConns == 0 {
			t.Error("Expected non-zero TotalConns")
		}

		// Verify stats methods work
		_ = stats.ConnectionUtilization()
		_ = stats.IdlePercentage()
		_ = stats.AvgAcquireTime()
		_ = stats.WaitRatio()
		_ = stats.HealthStatus()
	})
}

func TestPostgresPool_ContextCancellation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	// Setup PostgreSQL container
	pgContainer, err := SetupPostgres(ctx, t)
	if err != nil {
		t.Fatalf("Failed to setup postgres container: %v", err)
	}
	defer pgContainer.Terminate(ctx, t)

	// Create pool
	pool, err := database.NewPostgresPool(ctx, pgContainer.Config)
	if err != nil {
		t.Fatalf("Failed to create connection pool: %v", err)
	}
	defer pool.Close()

	t.Run("query respects context cancellation", func(t *testing.T) {
		queryCtx, cancel := context.WithCancel(ctx)
		cancel() // Cancel immediately

		var result int
		err := pool.Pool().QueryRow(queryCtx, "SELECT pg_sleep(10)").Scan(&result)
		if err == nil {
			t.Error("Expected error when context is cancelled")
		}
	})

	t.Run("query respects context timeout", func(t *testing.T) {
		queryCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
		defer cancel()

		var result int
		err := pool.Pool().QueryRow(queryCtx, "SELECT pg_sleep(5)").Scan(&result)
		if err == nil {
			t.Error("Expected timeout error")
		}
	})
}
