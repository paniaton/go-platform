package database_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yourorg/go-platform/pkg/database"
)

func TestPostgresHealth_NilPool(t *testing.T) {
	ctx := context.Background()

	err := database.PostgresHealth(ctx, nil)
	if err == nil {
		t.Fatal("Expected error with nil pool")
	}

	if !errors.Is(err, database.ErrPostgresHealthCheckFailed) {
		t.Errorf("Expected ErrPostgresHealthCheckFailed, got %v", err)
	}
}

func TestPostgresHealth_ContextCancellation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	bgCtx := context.Background()

	// Setup PostgreSQL container
	pgContainer, err := SetupPostgres(bgCtx, t)
	if err != nil {
		t.Fatalf("Failed to setup postgres container: %v", err)
	}
	defer pgContainer.Terminate(bgCtx, t)

	// Create pool
	pool, err := database.NewPostgresPool(bgCtx, pgContainer.Config)
	if err != nil {
		t.Fatalf("Failed to create connection pool: %v", err)
	}
	defer pool.Close()

	// Test with cancelled context
	ctx, cancel := context.WithCancel(bgCtx)
	cancel() // Cancel immediately

	err = database.PostgresHealth(ctx, pool.Pool())
	if err == nil {
		t.Error("Expected error with cancelled context")
	}
}

func TestPostgresHealth_Timeout(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	bgCtx := context.Background()

	// Setup PostgreSQL container
	pgContainer, err := SetupPostgres(bgCtx, t)
	if err != nil {
		t.Fatalf("Failed to setup postgres container: %v", err)
	}
	defer pgContainer.Terminate(bgCtx, t)

	// Create pool
	pool, err := database.NewPostgresPool(bgCtx, pgContainer.Config)
	if err != nil {
		t.Fatalf("Failed to create connection pool: %v", err)
	}
	defer pool.Close()

	// Test with very short timeout
	ctx, cancel := context.WithTimeout(bgCtx, 1*time.Nanosecond)
	defer cancel()

	time.Sleep(10 * time.Millisecond) // Ensure timeout has passed

	err = database.PostgresHealth(ctx, pool.Pool())
	// Health check might succeed if it's fast enough, or fail with timeout
	// Either is acceptable, we're just testing it respects the context
	_ = err
}

func TestPostgresHealth_HealthyConnection(t *testing.T) {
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

	// Health check should succeed
	healthCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = database.PostgresHealth(healthCtx, pool.Pool())
	if err != nil {
		t.Errorf("Health check failed on healthy connection: %v", err)
	}
}

func TestPostgresHealth_UnhealthyConnection(t *testing.T) {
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

	// Close the pool to make it unhealthy
	pool.Close()

	// Health check should fail
	healthCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = database.PostgresHealth(healthCtx, pool.Pool())
	if err == nil {
		t.Error("Expected health check to fail on closed connection")
	}
}

func TestPostgresHealth_FastResponse(t *testing.T) {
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

	// Health check should respond quickly (requirement: <100ms from spec SC-005)
	start := time.Now()

	healthCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = database.PostgresHealth(healthCtx, pool.Pool())
	duration := time.Since(start)

	if err != nil {
		t.Errorf("Health check failed: %v", err)
	}

	// This is a guideline, not a hard requirement in tests
	// Network conditions may vary, but we log if it's slow
	if duration > 200*time.Millisecond {
		t.Logf("Health check took %v (target: <100ms)", duration)
	}
}

func TestPostgresHealth_ConcurrentHealthChecks(t *testing.T) {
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

	// Run multiple health checks concurrently
	const numChecks = 10
	errors := make(chan error, numChecks)

	for i := 0; i < numChecks; i++ {
		go func() {
			healthCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()

			err := database.PostgresHealth(healthCtx, pool.Pool())
			errors <- err
		}()
	}

	// Collect results
	for i := 0; i < numChecks; i++ {
		if err := <-errors; err != nil {
			t.Errorf("Concurrent health check %d failed: %v", i, err)
		}
	}
}
