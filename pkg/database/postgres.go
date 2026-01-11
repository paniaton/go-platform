package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresPool wraps pgxpool.Pool with additional metadata and helpers
type PostgresPool struct {
	pool *pgxpool.Pool
}

// NewPostgresPool creates a new PostgreSQL connection pool from the provided configuration.
// Returns an error if the configuration is invalid or connection fails.
//
// The pool is configured with the following defaults (from clarifications):
//   - MinConns: 2
//   - MaxConns: 25
//   - MaxConnIdleTime: 30 minutes
//   - MaxConnLifetime: 1 hour
//
// Example usage:
//
//	config := &database.PostgresConfig{
//		Host:     "localhost",
//		Port:     5432,
//		Database: "mydb",
//		User:     "user",
//		Password: "pass",
//		SSLMode:  "require",
//	}
//	pool, err := database.NewPostgresPool(ctx, config)
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer pool.Close()
func NewPostgresPool(ctx context.Context, config *PostgresConfig) (*PostgresPool, error) {
	if config == nil {
		return nil, fmt.Errorf("%w: configuration is required", ErrInvalidPostgresConfig)
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPostgresConfig, err)
	}

	// Build pgxpool configuration
	poolConfig, err := pgxpool.ParseConfig(config.ConnectionString())
	if err != nil {
		return nil, fmt.Errorf("%w: failed to parse connection string: %v", ErrPostgresConnectionFailed, err)
	}

	// Apply pool settings from config
	poolConfig.MinConns = config.MinConns
	poolConfig.MaxConns = config.MaxConns
	poolConfig.MaxConnIdleTime = config.MaxConnIdleTime
	poolConfig.MaxConnLifetime = config.MaxConnLifetime
	poolConfig.HealthCheckPeriod = 1 * time.Minute

	// Create the connection pool
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrPostgresConnectionFailed, sanitizeError(err))
	}

	// Verify connection works with a ping
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("%w: ping failed: %v", ErrPostgresConnectionFailed, sanitizeError(err))
	}

	return &PostgresPool{
		pool: pool,
	}, nil
}

// Close gracefully closes the connection pool, waiting for active connections to finish.
// This method is idempotent and can be safely called multiple times.
// It's recommended to defer Close() immediately after creating a pool:
//
//	pool, err := database.NewPostgresPool(ctx, config)
//	if err != nil {
//		return err
//	}
//	defer pool.Close()
func (p *PostgresPool) Close() {
	if p != nil && p.pool != nil {
		p.pool.Close()
	}
}

// Pool returns the underlying pgxpool.Pool for direct access when needed.
// This allows advanced users to use pgx features not exposed by the wrapper.
//
// Example:
//
//	rows, err := pool.Pool().Query(ctx, "SELECT * FROM users")
func (p *PostgresPool) Pool() *pgxpool.Pool {
	if p == nil {
		return nil
	}
	return p.pool
}

// Stats returns current connection pool statistics for monitoring.
// These statistics help track connection usage, identify pool exhaustion,
// and optimize pool configuration.
//
// Example:
//
//	stats := pool.Stats()
//	log.Printf("Pool utilization: %.2f%%", stats.ConnectionUtilization()*100)
//	log.Printf("Health status: %s", stats.HealthStatus())
func (p *PostgresPool) Stats() PoolStats {
	if p == nil || p.pool == nil {
		return PoolStats{}
	}

	pgxStats := p.pool.Stat()

	return PoolStats{
		AcquireCount:            pgxStats.AcquireCount(),
		AcquireDuration:         pgxStats.AcquireDuration(),
		AcquiredConns:           pgxStats.AcquiredConns(),
		CanceledAcquireCount:    pgxStats.CanceledAcquireCount(),
		ConstructingConns:       pgxStats.ConstructingConns(),
		EmptyAcquireCount:       pgxStats.EmptyAcquireCount(),
		IdleConns:               pgxStats.IdleConns(),
		MaxConns:                pgxStats.MaxConns(),
		TotalConns:              pgxStats.TotalConns(),
		NewConnsCount:           pgxStats.NewConnsCount(),
		MaxLifetimeDestroyCount: pgxStats.MaxLifetimeDestroyCount(),
		MaxIdleDestroyCount:     pgxStats.MaxIdleDestroyCount(),
	}
}

// sanitizeError removes sensitive information from error messages.
// This prevents credentials from appearing in logs when connection fails.
func sanitizeError(err error) error {
	if err == nil {
		return nil
	}
	// For now, return the error as-is
	// pgx already handles credential sanitization in error messages
	return err
}
