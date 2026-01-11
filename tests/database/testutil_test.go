package database_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
	"github.com/yourorg/go-platform/pkg/database"
)

// PostgresTestContainer represents a PostgreSQL test container with configuration
type PostgresTestContainer struct {
	Container *postgres.PostgresContainer
	Config    *database.PostgresConfig
}

// RedisTestContainer represents a Redis test container with configuration
type RedisTestContainer struct {
	Container *redis.RedisContainer
	Config    *database.RedisConfig
}

// SetupPostgres creates and starts a PostgreSQL test container.
// Returns a PostgresTestContainer with connection configuration.
// The caller is responsible for calling Terminate() to clean up.
func SetupPostgres(ctx context.Context, t *testing.T) (*PostgresTestContainer, error) {
	t.Helper()

	container, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second)),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to start postgres container: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get container host: %w", err)
	}

	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		return nil, fmt.Errorf("failed to get mapped port: %w", err)
	}

	config := &database.PostgresConfig{
		Host:     host,
		Port:     port.Int(),
		Database: "testdb",
		User:     "testuser",
		Password: "testpass",
		SSLMode:  "disable",
		// Use smaller pool for tests
		MinConns:        1,
		MaxConns:        10,
		MaxConnIdleTime: 5 * time.Minute,
		MaxConnLifetime: 10 * time.Minute,
	}

	return &PostgresTestContainer{
		Container: container,
		Config:    config,
	}, nil
}

// Terminate stops and removes the PostgreSQL test container
func (p *PostgresTestContainer) Terminate(ctx context.Context, t *testing.T) error {
	t.Helper()
	if p.Container != nil {
		return p.Container.Terminate(ctx)
	}
	return nil
}

// SetupRedis creates and starts a Redis test container.
// Returns a RedisTestContainer with connection configuration.
// The caller is responsible for calling Terminate() to clean up.
func SetupRedis(ctx context.Context, t *testing.T) (*RedisTestContainer, error) {
	t.Helper()

	container, err := redis.Run(ctx,
		"redis:7-alpine",
		testcontainers.WithWaitStrategy(
			wait.ForLog("Ready to accept connections").
				WithStartupTimeout(30*time.Second)),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to start redis container: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get container host: %w", err)
	}

	port, err := container.MappedPort(ctx, "6379")
	if err != nil {
		return nil, fmt.Errorf("failed to get mapped port: %w", err)
	}

	config := &database.RedisConfig{
		Host: host,
		Port: port.Int(),
		DB:   0,
		// Test-appropriate timeouts
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		MaxRetries:   3,
	}

	return &RedisTestContainer{
		Container: container,
		Config:    config,
	}, nil
}

// Terminate stops and removes the Redis test container
func (r *RedisTestContainer) Terminate(ctx context.Context, t *testing.T) error {
	t.Helper()
	if r.Container != nil {
		return r.Container.Terminate(ctx)
	}
	return nil
}

// SetupPostgresWithPassword creates a PostgreSQL container with a custom password
func SetupPostgresWithPassword(ctx context.Context, t *testing.T, password string) (*PostgresTestContainer, error) {
	t.Helper()

	container, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword(password),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second)),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to start postgres container: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get container host: %w", err)
	}

	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		return nil, fmt.Errorf("failed to get mapped port: %w", err)
	}

	config := &database.PostgresConfig{
		Host:            host,
		Port:            port.Int(),
		Database:        "testdb",
		User:            "testuser",
		Password:        password,
		SSLMode:         "disable",
		MinConns:        1,
		MaxConns:        10,
		MaxConnIdleTime: 5 * time.Minute,
		MaxConnLifetime: 10 * time.Minute,
	}

	return &PostgresTestContainer{
		Container: container,
		Config:    config,
	}, nil
}

// SetupRedisWithPassword creates a Redis container with password authentication
func SetupRedisWithPassword(ctx context.Context, t *testing.T, password string) (*RedisTestContainer, error) {
	t.Helper()

	container, err := redis.Run(ctx,
		"redis:7-alpine",
		redis.WithSnapshotting(10, 1),
		redis.WithLogLevel(redis.LogLevelVerbose),
		testcontainers.WithWaitStrategy(
			wait.ForLog("Ready to accept connections").
				WithStartupTimeout(30*time.Second)),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to start redis container: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get container host: %w", err)
	}

	port, err := container.MappedPort(ctx, "6379")
	if err != nil {
		return nil, fmt.Errorf("failed to get mapped port: %w", err)
	}

	config := &database.RedisConfig{
		Host:         host,
		Port:         port.Int(),
		Password:     password,
		DB:           0,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		MaxRetries:   3,
	}

	return &RedisTestContainer{
		Container: container,
		Config:    config,
	}, nil
}
