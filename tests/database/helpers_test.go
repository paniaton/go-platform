package database_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yourorg/go-platform/pkg/database"
)

// T057: Test WithTransaction helper
func TestWithTransaction_Commit(t *testing.T) {
	// This test verifies that WithTransaction commits when function succeeds
	t.Skip("Requires PostgreSQL - tested in integration tests")
}

func TestWithTransaction_Rollback(t *testing.T) {
	// This test verifies that WithTransaction rolls back on error
	t.Skip("Requires PostgreSQL - tested in integration tests")
}

func TestWithTransaction_Panic(t *testing.T) {
	// This test verifies that WithTransaction rolls back on panic and re-panics
	t.Skip("Requires PostgreSQL - tested in integration tests")
}

func TestWithTransaction_NilPool(t *testing.T) {
	// Test error handling when pool is nil
	ctx := context.Background()
	err := database.WithTransaction(ctx, nil, func(tx pgx.Tx) error {
		return nil
	})

	if err == nil {
		t.Fatal("expected error for nil pool, got nil")
	}

	if !errors.Is(err, database.ErrTransactionFailed) {
		t.Errorf("expected ErrTransactionFailed, got %v", err)
	}
}

func TestWithTransaction_ContextCanceled(t *testing.T) {
	// Test that canceled context is handled correctly
	t.Skip("Requires PostgreSQL - tested in integration tests")
}

// T058: Test context-aware query helpers
func TestQueryRow_Success(t *testing.T) {
	// Test successful single row query
	t.Skip("Requires PostgreSQL - tested in integration tests")
}

func TestQueryRow_NoRows(t *testing.T) {
	// Test query that returns no rows
	t.Skip("Requires PostgreSQL - tested in integration tests")
}

func TestQuery_Success(t *testing.T) {
	// Test successful multi-row query
	t.Skip("Requires PostgreSQL - tested in integration tests")
}

func TestExec_Success(t *testing.T) {
	// Test successful exec operation
	t.Skip("Requires PostgreSQL - tested in integration tests")
}

// T059: Test bulk operations
func TestBulkInsert_Success(t *testing.T) {
	// Test successful bulk insert
	t.Skip("Requires PostgreSQL - tested in integration tests")
}

func TestBulkInsert_EmptyData(t *testing.T) {
	// Test that empty data returns appropriate error
	ctx := context.Background()
	err := database.BulkInsert(ctx, nil, "test_table", []string{"col1", "col2"}, nil)

	if err == nil {
		t.Fatal("expected error for empty data, got nil")
	}

	if !errors.Is(err, database.ErrBulkInsertFailed) {
		t.Errorf("expected ErrBulkInsertFailed, got %v", err)
	}
}

func TestBulkInsert_InvalidColumns(t *testing.T) {
	// Test that empty columns return appropriate error
	ctx := context.Background()
	data := [][]interface{}{{"value1", "value2"}}
	err := database.BulkInsert(ctx, nil, "test_table", []string{}, data)

	if err == nil {
		t.Fatal("expected error for empty columns, got nil")
	}

	if !errors.Is(err, database.ErrBulkInsertFailed) {
		t.Errorf("expected ErrBulkInsertFailed, got %v", err)
	}
}

// T060: Test error context enrichment
func TestEnrichError_AddsContext(t *testing.T) {
	originalErr := errors.New("original error")
	enrichedErr := database.EnrichError(originalErr, "SELECT", "additional context")

	if enrichedErr == nil {
		t.Fatal("enriched error should not be nil")
	}

	errMsg := enrichedErr.Error()
	if errMsg == originalErr.Error() {
		t.Error("error should be enriched with context")
	}

	// Should contain operation type
	if len(errMsg) <= len(originalErr.Error()) {
		t.Error("enriched error should be longer than original")
	}
}

func TestEnrichError_NilError(t *testing.T) {
	enrichedErr := database.EnrichError(nil, "SELECT", "context")
	if enrichedErr != nil {
		t.Error("enriching nil error should return nil")
	}
}

func TestEnrichError_PreservesOriginal(t *testing.T) {
	originalErr := database.ErrQueryFailed
	enrichedErr := database.EnrichError(originalErr, "SELECT", "test query")

	// Should still be unwrappable to the original error
	if !errors.Is(enrichedErr, database.ErrQueryFailed) {
		t.Error("enriched error should preserve original error type")
	}
}

// T061: Test retry helpers
func TestRetryWithBackoff_Success(t *testing.T) {
	attempts := 0
	err := database.RetryWithBackoff(context.Background(), 3, 10*time.Millisecond, func() error {
		attempts++
		if attempts < 2 {
			return errors.New("temporary error")
		}
		return nil
	})

	if err != nil {
		t.Errorf("expected success after retries, got %v", err)
	}

	if attempts != 2 {
		t.Errorf("expected 2 attempts, got %d", attempts)
	}
}

func TestRetryWithBackoff_MaxRetriesExceeded(t *testing.T) {
	attempts := 0
	err := database.RetryWithBackoff(context.Background(), 3, 10*time.Millisecond, func() error {
		attempts++
		return errors.New("persistent error")
	})

	if err == nil {
		t.Fatal("expected error after max retries exceeded")
	}

	if attempts != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts)
	}
}

func TestRetryWithBackoff_ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	attempts := 0
	err := database.RetryWithBackoff(ctx, 5, 100*time.Millisecond, func() error {
		attempts++
		return errors.New("error")
	})

	if err == nil {
		t.Fatal("expected error when context is canceled")
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled error, got %v", err)
	}

	// Should not retry when context is already canceled
	if attempts > 1 {
		t.Errorf("expected at most 1 attempt with canceled context, got %d", attempts)
	}
}

// T062: Test connection validation helpers
func TestValidatePool_Healthy(t *testing.T) {
	// Test that healthy pool passes validation
	t.Skip("Requires PostgreSQL - tested in integration tests")
}

func TestValidatePool_Unhealthy(t *testing.T) {
	// Test that unhealthy pool fails validation
	t.Skip("Requires PostgreSQL - tested in integration tests")
}

func TestValidatePool_NilPool(t *testing.T) {
	ctx := context.Background()
	err := database.ValidatePool(ctx, nil)

	if err == nil {
		t.Fatal("expected error for nil pool, got nil")
	}

	if !errors.Is(err, database.ErrPostgresHealthCheckFailed) {
		t.Errorf("expected ErrPostgresHealthCheckFailed, got %v", err)
	}
}
