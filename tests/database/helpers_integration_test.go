package database_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yourorg/go-platform/pkg/database"
)

func TestWithTransaction_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	ctx := context.Background()

	// Setup PostgreSQL test container
	container, err := SetupPostgres(ctx, t)
	if err != nil {
		t.Fatalf("Failed to setup PostgreSQL: %v", err)
	}
	defer container.Container.Terminate(ctx)

	// Create pool
	pool, err := database.NewPostgresPool(ctx, container.Config)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}
	defer pool.Close()

	// Create test table
	_, err = pool.Pool().Exec(ctx, `
		CREATE TABLE IF NOT EXISTS test_transactions (
			id SERIAL PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}

	t.Run("Commit on success", func(t *testing.T) {
		// Clear table
		_, err := pool.Pool().Exec(ctx, "TRUNCATE test_transactions")
		if err != nil {
			t.Fatalf("Failed to truncate table: %v", err)
		}

		// Execute transaction
		err = database.WithTransaction(ctx, pool.Pool(), func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "INSERT INTO test_transactions (value) VALUES ($1)", "test_value")
			return err
		})

		if err != nil {
			t.Errorf("Transaction failed: %v", err)
		}

		// Verify data was committed
		var count int
		err = pool.Pool().QueryRow(ctx, "SELECT COUNT(*) FROM test_transactions WHERE value = $1", "test_value").Scan(&count)
		if err != nil {
			t.Fatalf("Failed to query count: %v", err)
		}

		if count != 1 {
			t.Errorf("Expected 1 row, got %d", count)
		}
	})

	t.Run("Rollback on error", func(t *testing.T) {
		// Clear table
		_, err := pool.Pool().Exec(ctx, "TRUNCATE test_transactions")
		if err != nil {
			t.Fatalf("Failed to truncate table: %v", err)
		}

		// Execute transaction that fails
		expectedErr := errors.New("intentional error")
		err = database.WithTransaction(ctx, pool.Pool(), func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "INSERT INTO test_transactions (value) VALUES ($1)", "rollback_value")
			if err != nil {
				return err
			}
			return expectedErr
		})

		if err == nil {
			t.Fatal("Expected error from transaction")
		}

		if !errors.Is(err, expectedErr) {
			t.Errorf("Expected error to be %v, got %v", expectedErr, err)
		}

		// Verify data was rolled back
		var count int
		err = pool.Pool().QueryRow(ctx, "SELECT COUNT(*) FROM test_transactions WHERE value = $1", "rollback_value").Scan(&count)
		if err != nil {
			t.Fatalf("Failed to query count: %v", err)
		}

		if count != 0 {
			t.Errorf("Expected 0 rows (rolled back), got %d", count)
		}
	})

	t.Run("Rollback on panic", func(t *testing.T) {
		// Clear table
		_, err := pool.Pool().Exec(ctx, "TRUNCATE test_transactions")
		if err != nil {
			t.Fatalf("Failed to truncate table: %v", err)
		}

		// Test that panic causes rollback and re-panics
		defer func() {
			if r := recover(); r == nil {
				t.Error("Expected panic to be re-thrown")
			}
		}()

		_ = database.WithTransaction(ctx, pool.Pool(), func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "INSERT INTO test_transactions (value) VALUES ($1)", "panic_value")
			if err != nil {
				return err
			}
			panic("intentional panic")
		})

		// Verify data was rolled back
		var count int
		err = pool.Pool().QueryRow(ctx, "SELECT COUNT(*) FROM test_transactions WHERE value = $1", "panic_value").Scan(&count)
		if err != nil {
			t.Fatalf("Failed to query count: %v", err)
		}

		if count != 0 {
			t.Errorf("Expected 0 rows (rolled back after panic), got %d", count)
		}
	})

	t.Run("Context timeout", func(t *testing.T) {
		// Create a context with very short timeout
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
		defer cancel()

		// Wait for context to expire
		time.Sleep(10 * time.Millisecond)

		err := database.WithTransaction(ctx, pool.Pool(), func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "INSERT INTO test_transactions (value) VALUES ($1)", "timeout_value")
			return err
		})

		if err == nil {
			t.Error("Expected error due to context timeout")
		}
	})
}

func TestBulkInsert_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	ctx := context.Background()

	// Setup PostgreSQL test container
	container, err := SetupPostgres(ctx, t)
	if err != nil {
		t.Fatalf("Failed to setup PostgreSQL: %v", err)
	}
	defer container.Container.Terminate(ctx)

	// Create pool
	pool, err := database.NewPostgresPool(ctx, container.Config)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}
	defer pool.Close()

	// Create test table
	_, err = pool.Pool().Exec(ctx, `
		CREATE TABLE IF NOT EXISTS test_bulk_insert (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			age INT NOT NULL,
			email TEXT
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}

	t.Run("Bulk insert success", func(t *testing.T) {
		// Clear table
		_, err := pool.Pool().Exec(ctx, "TRUNCATE test_bulk_insert")
		if err != nil {
			t.Fatalf("Failed to truncate table: %v", err)
		}

		// Prepare bulk data
		columns := []string{"name", "age", "email"}
		data := [][]interface{}{
			{"Alice", 30, "alice@example.com"},
			{"Bob", 25, "bob@example.com"},
			{"Charlie", 35, "charlie@example.com"},
		}

		// Execute bulk insert
		err = database.BulkInsert(ctx, pool.Pool(), "test_bulk_insert", columns, data)
		if err != nil {
			t.Errorf("Bulk insert failed: %v", err)
		}

		// Verify data was inserted
		var count int
		err = pool.Pool().QueryRow(ctx, "SELECT COUNT(*) FROM test_bulk_insert").Scan(&count)
		if err != nil {
			t.Fatalf("Failed to query count: %v", err)
		}

		if count != 3 {
			t.Errorf("Expected 3 rows, got %d", count)
		}

		// Verify specific data
		var name string
		var age int
		err = pool.Pool().QueryRow(ctx, "SELECT name, age FROM test_bulk_insert WHERE email = $1", "bob@example.com").Scan(&name, &age)
		if err != nil {
			t.Fatalf("Failed to query row: %v", err)
		}

		if name != "Bob" || age != 25 {
			t.Errorf("Expected Bob age 25, got %s age %d", name, age)
		}
	})

	t.Run("Large bulk insert", func(t *testing.T) {
		// Clear table
		_, err := pool.Pool().Exec(ctx, "TRUNCATE test_bulk_insert")
		if err != nil {
			t.Fatalf("Failed to truncate table: %v", err)
		}

		// Prepare large dataset (1000 rows)
		columns := []string{"name", "age", "email"}
		data := make([][]interface{}, 1000)
		for i := 0; i < 1000; i++ {
			data[i] = []interface{}{
				"User" + string(rune(i)),
				20 + (i % 50),
				"user" + string(rune(i)) + "@example.com",
			}
		}

		// Execute bulk insert
		err = database.BulkInsert(ctx, pool.Pool(), "test_bulk_insert", columns, data)
		if err != nil {
			t.Errorf("Large bulk insert failed: %v", err)
		}

		// Verify count
		var count int
		err = pool.Pool().QueryRow(ctx, "SELECT COUNT(*) FROM test_bulk_insert").Scan(&count)
		if err != nil {
			t.Fatalf("Failed to query count: %v", err)
		}

		if count != 1000 {
			t.Errorf("Expected 1000 rows, got %d", count)
		}
	})
}

func TestValidatePool_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	ctx := context.Background()

	// Setup PostgreSQL test container
	container, err := SetupPostgres(ctx, t)
	if err != nil {
		t.Fatalf("Failed to setup PostgreSQL: %v", err)
	}
	defer container.Container.Terminate(ctx)

	// Create pool
	pool, err := database.NewPostgresPool(ctx, container.Config)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}
	defer pool.Close()

	t.Run("Healthy pool", func(t *testing.T) {
		err := database.ValidatePool(ctx, pool.Pool())
		if err != nil {
			t.Errorf("ValidatePool failed for healthy pool: %v", err)
		}
	})

	t.Run("Pool with timeout context", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err := database.ValidatePool(ctx, pool.Pool())
		if err != nil {
			t.Errorf("ValidatePool failed with timeout context: %v", err)
		}
	})
}
