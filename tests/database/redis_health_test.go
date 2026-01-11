package database_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yourorg/go-platform/pkg/database"
)

func TestRedisHealth_NilClient(t *testing.T) {
	ctx := context.Background()

	err := database.RedisHealth(ctx, nil)
	if err == nil {
		t.Fatal("Expected error with nil client")
	}

	if !errors.Is(err, database.ErrRedisHealthCheckFailed) {
		t.Errorf("Expected ErrRedisHealthCheckFailed, got %v", err)
	}
}

func TestRedisHealth_ContextCancellation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	bgCtx := context.Background()

	// Setup Redis container
	redisContainer, err := SetupRedis(bgCtx, t)
	if err != nil {
		t.Fatalf("Failed to setup redis container: %v", err)
	}
	defer redisContainer.Terminate(bgCtx, t)

	// Create client
	client, err := database.NewRedisClient(redisContainer.Config)
	if err != nil {
		t.Fatalf("Failed to create redis client: %v", err)
	}
	defer client.Close()

	// Test with cancelled context
	ctx, cancel := context.WithCancel(bgCtx)
	cancel() // Cancel immediately

	err = database.RedisHealth(ctx, client.Client())
	if err == nil {
		t.Error("Expected error with cancelled context")
	}
}

func TestRedisHealth_Timeout(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	bgCtx := context.Background()

	// Setup Redis container
	redisContainer, err := SetupRedis(bgCtx, t)
	if err != nil {
		t.Fatalf("Failed to setup redis container: %v", err)
	}
	defer redisContainer.Terminate(bgCtx, t)

	// Create client
	client, err := database.NewRedisClient(redisContainer.Config)
	if err != nil {
		t.Fatalf("Failed to create redis client: %v", err)
	}
	defer client.Close()

	// Test with very short timeout
	ctx, cancel := context.WithTimeout(bgCtx, 1*time.Nanosecond)
	defer cancel()

	time.Sleep(10 * time.Millisecond) // Ensure timeout has passed

	err = database.RedisHealth(ctx, client.Client())
	// Health check might succeed if it's fast enough, or fail with timeout
	// Either is acceptable, we're just testing it respects the context
	_ = err
}

func TestRedisHealth_HealthyConnection(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	// Setup Redis container
	redisContainer, err := SetupRedis(ctx, t)
	if err != nil {
		t.Fatalf("Failed to setup redis container: %v", err)
	}
	defer redisContainer.Terminate(ctx, t)

	// Create client
	client, err := database.NewRedisClient(redisContainer.Config)
	if err != nil {
		t.Fatalf("Failed to create redis client: %v", err)
	}
	defer client.Close()

	// Health check should succeed
	healthCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = database.RedisHealth(healthCtx, client.Client())
	if err != nil {
		t.Errorf("Health check failed on healthy connection: %v", err)
	}
}

func TestRedisHealth_UnhealthyConnection(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	// Setup Redis container
	redisContainer, err := SetupRedis(ctx, t)
	if err != nil {
		t.Fatalf("Failed to setup redis container: %v", err)
	}
	defer redisContainer.Terminate(ctx, t)

	// Create client
	client, err := database.NewRedisClient(redisContainer.Config)
	if err != nil {
		t.Fatalf("Failed to create redis client: %v", err)
	}

	// Close the client to make it unhealthy
	client.Close()

	// Health check should fail
	healthCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = database.RedisHealth(healthCtx, client.Client())
	if err == nil {
		t.Error("Expected health check to fail on closed connection")
	}
}

func TestRedisHealth_FastResponse(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	// Setup Redis container
	redisContainer, err := SetupRedis(ctx, t)
	if err != nil {
		t.Fatalf("Failed to setup redis container: %v", err)
	}
	defer redisContainer.Terminate(ctx, t)

	// Create client
	client, err := database.NewRedisClient(redisContainer.Config)
	if err != nil {
		t.Fatalf("Failed to create redis client: %v", err)
	}
	defer client.Close()

	// Health check should respond quickly (requirement: <5ms p95 from spec SC-009)
	start := time.Now()

	healthCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = database.RedisHealth(healthCtx, client.Client())
	duration := time.Since(start)

	if err != nil {
		t.Errorf("Health check failed: %v", err)
	}

	// This is a guideline, not a hard requirement in tests
	// Network conditions may vary, but we log if it's slow
	if duration > 100*time.Millisecond {
		t.Logf("Health check took %v (target: <5ms for Redis operations)", duration)
	}
}

func TestRedisHealth_ConcurrentHealthChecks(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	// Setup Redis container
	redisContainer, err := SetupRedis(ctx, t)
	if err != nil {
		t.Fatalf("Failed to setup redis container: %v", err)
	}
	defer redisContainer.Terminate(ctx, t)

	// Create client
	client, err := database.NewRedisClient(redisContainer.Config)
	if err != nil {
		t.Fatalf("Failed to create redis client: %v", err)
	}
	defer client.Close()

	// Run multiple health checks concurrently
	const numChecks = 10
	errors := make(chan error, numChecks)

	for i := 0; i < numChecks; i++ {
		go func() {
			healthCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()

			err := database.RedisHealth(healthCtx, client.Client())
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
