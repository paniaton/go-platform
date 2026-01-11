package database_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/yourorg/go-platform/pkg/database"
)

func TestNewPostgresPool_InvalidConfig(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name          string
		config        *database.PostgresConfig
		errorContains string
	}{
		{
			name:          "nil config",
			config:        nil,
			errorContains: "configuration is required",
		},
		{
			name: "missing host",
			config: &database.PostgresConfig{
				Port:     5432,
				Database: "testdb",
				User:     "testuser",
				Password: "testpass",
				SSLMode:  "disable",
			},
			errorContains: "host is required",
		},
		{
			name: "invalid SSL mode",
			config: &database.PostgresConfig{
				Host:     "localhost",
				Port:     5432,
				Database: "testdb",
				User:     "testuser",
				Password: "testpass",
				SSLMode:  "invalid-mode",
			},
			errorContains: "SSL mode",
		},
		{
			name: "invalid pool config - min > max",
			config: &database.PostgresConfig{
				Host:     "localhost",
				Port:     5432,
				Database: "testdb",
				User:     "testuser",
				Password: "testpass",
				SSLMode:  "disable",
				MinConns: 10,
				MaxConns: 5,
			},
			errorContains: "min_conns cannot be greater than max_conns",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pool, err := database.NewPostgresPool(ctx, tt.config)
			if err == nil {
				if pool != nil {
					pool.Close()
				}
				t.Fatalf("expected error containing %q, got nil", tt.errorContains)
			}
			if !strings.Contains(err.Error(), tt.errorContains) {
				t.Errorf("error %q does not contain %q", err.Error(), tt.errorContains)
			}
			if pool != nil {
				t.Error("pool should be nil when error is returned")
			}
		})
	}
}

func TestNewPostgresPool_ConnectionStringFormat(t *testing.T) {
	// This test verifies the connection string is properly formatted
	// We can't actually connect without a real database, but we can test the string format
	config := &database.PostgresConfig{
		Host:            "testhost",
		Port:            5433,
		Database:        "mydb",
		User:            "myuser",
		Password:        "mypass",
		SSLMode:         "verify-full",
		MinConns:        2,
		MaxConns:        25,
		MaxConnIdleTime: 30 * time.Minute,
		MaxConnLifetime: 1 * time.Hour,
		ConnectTimeout:  5 * time.Second,
	}

	connStr := config.ConnectionString()

	// Verify key components
	expectedParts := []string{
		"host=testhost",
		"port=5433",
		"dbname=mydb",
		"user=myuser",
		"sslmode=verify-full",
	}

	for _, part := range expectedParts {
		if !strings.Contains(connStr, part) {
			t.Errorf("connection string missing %q", part)
		}
	}

	// Password should be included (but not logged separately)
	if !strings.Contains(connStr, "password=mypass") {
		t.Error("connection string missing password parameter")
	}
}

func TestPostgresPool_CloseIdempotent(t *testing.T) {
	// Test that Close() can be called multiple times safely
	// This is important for defer statements and error handling

	// We'll need a real pool for this test, skip for now
	t.Skip("Requires real database connection - tested in integration tests")
}

func TestPostgresPool_PoolAccessor(t *testing.T) {
	// Test that Pool() returns the underlying pgxpool.Pool
	// This allows advanced users to access pgx features directly

	t.Skip("Requires real database connection - tested in integration tests")
}

func TestPostgresPool_Stats(t *testing.T) {
	// Test that Stats() returns connection pool statistics

	t.Skip("Requires real database connection - tested in integration tests")
}
