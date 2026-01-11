package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresHealth performs a health check on the PostgreSQL connection pool.
// Returns nil if healthy, or an error describing the health issue.
//
// This function executes a simple query (SELECT 1) to verify:
//   - The pool can acquire a connection
//   - The database is responsive
//   - Network connectivity is working
//
// The health check respects context cancellation and timeouts.
// For production use, set a reasonable timeout (e.g., 5 seconds).
//
// Example usage:
//
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//
//	if err := database.PostgresHealth(ctx, pool.Pool()); err != nil {
//		log.Printf("PostgreSQL unhealthy: %v", err)
//		// Return 503 Service Unavailable or similar
//	}
func PostgresHealth(ctx context.Context, pool *pgxpool.Pool) error {
	if pool == nil {
		return fmt.Errorf("%w: pool is nil", ErrPostgresHealthCheckFailed)
	}

	// Execute a simple query to verify the connection works
	// SELECT 1 is lightweight and supported by all PostgreSQL versions
	var result int
	err := pool.QueryRow(ctx, "SELECT 1").Scan(&result)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrPostgresHealthCheckFailed, err)
	}

	if result != 1 {
		return fmt.Errorf("%w: unexpected result from health check query", ErrPostgresHealthCheckFailed)
	}

	return nil
}
