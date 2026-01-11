package database

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WithTransaction executes a function within a PostgreSQL transaction.
// It automatically commits on success or rolls back on error.
// If the function panics, the transaction is rolled back and the panic is re-raised.
//
// This helper simplifies transaction management by handling the boilerplate
// of Begin, Commit, and Rollback operations.
//
// Example usage:
//
//	err := database.WithTransaction(ctx, pool, func(tx pgx.Tx) error {
//	    _, err := tx.Exec(ctx, "INSERT INTO users (name) VALUES ($1)", "Alice")
//	    if err != nil {
//	        return err
//	    }
//	    _, err = tx.Exec(ctx, "INSERT INTO logs (action) VALUES ($1)", "user_created")
//	    return err
//	})
func WithTransaction(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	if pool == nil {
		return fmt.Errorf("%w: pool is nil", ErrTransactionFailed)
	}

	// Begin transaction
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%w: failed to begin transaction: %v", ErrTransactionFailed, err)
	}

	// Set up deferred rollback in case of panic
	defer func() {
		if p := recover(); p != nil {
			// Rollback on panic
			tx.Rollback(ctx)
			// Re-raise the panic
			panic(p)
		}
	}()

	// Execute the function
	err = fn(tx)
	if err != nil {
		// Rollback on error
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("%w: rollback failed: %v (original error: %v)", ErrTransactionFailed, rbErr, err)
		}
		return err
	}

	// Commit on success
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("%w: commit failed: %v", ErrTransactionFailed, err)
	}

	return nil
}

// BulkInsert performs a bulk insert operation using PostgreSQL COPY protocol
// for optimal performance with large datasets.
//
// The columns parameter specifies the column names in order.
// The data parameter is a slice of rows, where each row is a slice of values
// corresponding to the columns.
//
// This is significantly faster than individual INSERT statements for large
// datasets (100+ rows).
//
// Example usage:
//
//	columns := []string{"name", "email", "age"}
//	data := [][]interface{}{
//	    {"Alice", "alice@example.com", 30},
//	    {"Bob", "bob@example.com", 25},
//	    {"Charlie", "charlie@example.com", 35},
//	}
//	err := database.BulkInsert(ctx, pool, "users", columns, data)
func BulkInsert(ctx context.Context, pool *pgxpool.Pool, tableName string, columns []string, data [][]interface{}) error {
	if pool == nil {
		return fmt.Errorf("%w: pool is nil", ErrBulkInsertFailed)
	}

	if len(columns) == 0 {
		return fmt.Errorf("%w: columns cannot be empty", ErrBulkInsertFailed)
	}

	if len(data) == 0 {
		return fmt.Errorf("%w: data cannot be empty", ErrBulkInsertFailed)
	}

	// Build column list
	columnList := strings.Join(columns, ", ")

	// Use CopyFrom for efficient bulk insert
	rows := make([][]interface{}, len(data))
	copy(rows, data)

	// Execute bulk insert using COPY
	copyCount, err := pool.CopyFrom(
		ctx,
		pgx.Identifier{tableName},
		columns,
		pgx.CopyFromRows(rows),
	)

	if err != nil {
		return fmt.Errorf("%w: failed to copy data to %s(%s): %v", ErrBulkInsertFailed, tableName, columnList, err)
	}

	// Verify all rows were inserted
	if copyCount != int64(len(data)) {
		return fmt.Errorf("%w: expected to insert %d rows, but inserted %d", ErrBulkInsertFailed, len(data), copyCount)
	}

	return nil
}

// EnrichError adds contextual information to an error for better debugging.
// It wraps the original error with operation type and additional context.
//
// This is useful for adding query details, table names, or other context
// to database errors without losing the original error type.
//
// Example usage:
//
//	err := pool.QueryRow(ctx, query).Scan(&result)
//	if err != nil {
//	    return database.EnrichError(err, "SELECT", "fetching user by ID")
//	}
func EnrichError(err error, operation string, context string) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("%s operation failed (%s): %w", operation, context, err)
}

// RetryWithBackoff retries a function with exponential backoff.
// It's useful for handling transient database errors like connection issues.
//
// The function will retry up to maxRetries times, with delays between retries
// increasing exponentially starting from initialDelay.
//
// The retry stops immediately if:
//   - The function succeeds (returns nil)
//   - The context is canceled
//   - maxRetries is reached
//
// Example usage:
//
//	err := database.RetryWithBackoff(ctx, 3, 100*time.Millisecond, func() error {
//	    return pool.Ping(ctx)
//	})
func RetryWithBackoff(ctx context.Context, maxRetries int, initialDelay time.Duration, fn func() error) error {
	var lastErr error
	delay := initialDelay

	for attempt := 0; attempt < maxRetries; attempt++ {
		// Check if context is canceled before attempting
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Execute the function
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// Don't sleep after the last attempt
		if attempt < maxRetries-1 {
			// Wait with exponential backoff
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
				// Double the delay for next attempt (exponential backoff)
				delay *= 2
			}
		}
	}

	return lastErr
}

// ValidatePool performs a health check on the PostgreSQL connection pool.
// It verifies that the pool can execute a simple query.
//
// This is useful for application health endpoints or startup checks.
//
// Example usage:
//
//	func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
//	    ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
//	    defer cancel()
//
//	    if err := database.ValidatePool(ctx, pool); err != nil {
//	        http.Error(w, "Database unhealthy", http.StatusServiceUnavailable)
//	        return
//	    }
//	    w.WriteHeader(http.StatusOK)
//	}
func ValidatePool(ctx context.Context, pool *pgxpool.Pool) error {
	return PostgresHealth(ctx, pool)
}
