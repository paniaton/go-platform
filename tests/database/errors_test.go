package database_test

import (
	"errors"
	"testing"

	"github.com/yourorg/go-platform/pkg/database"
)

func TestPostgreSQLErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "invalid config error",
			err:  database.ErrInvalidPostgresConfig,
			want: "invalid PostgreSQL configuration",
		},
		{
			name: "connection failed error",
			err:  database.ErrPostgresConnectionFailed,
			want: "failed to connect to PostgreSQL",
		},
		{
			name: "pool closed error",
			err:  database.ErrPostgresPoolClosed,
			want: "PostgreSQL connection pool is closed",
		},
		{
			name: "health check failed error",
			err:  database.ErrPostgresHealthCheckFailed,
			want: "PostgreSQL health check failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.want {
				t.Errorf("error message = %q, want %q", tt.err.Error(), tt.want)
			}
		})
	}
}

func TestRedisErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "invalid config error",
			err:  database.ErrInvalidRedisConfig,
			want: "invalid Redis configuration",
		},
		{
			name: "connection failed error",
			err:  database.ErrRedisConnectionFailed,
			want: "failed to connect to Redis",
		},
		{
			name: "client closed error",
			err:  database.ErrRedisClientClosed,
			want: "Redis client is closed",
		},
		{
			name: "health check failed error",
			err:  database.ErrRedisHealthCheckFailed,
			want: "Redis health check failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.want {
				t.Errorf("error message = %q, want %q", tt.err.Error(), tt.want)
			}
		})
	}
}

func TestConfigurationErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "missing host",
			err:  database.ErrMissingHost,
			want: "missing required field: host",
		},
		{
			name: "missing port",
			err:  database.ErrMissingPort,
			want: "missing required field: port",
		},
		{
			name: "missing database",
			err:  database.ErrMissingDatabase,
			want: "missing required field: database",
		},
		{
			name: "missing user",
			err:  database.ErrMissingUser,
			want: "missing required field: user",
		},
		{
			name: "missing password",
			err:  database.ErrMissingPassword,
			want: "missing required field: password",
		},
		{
			name: "invalid SSL mode",
			err:  database.ErrInvalidSSLMode,
			want: "invalid SSL mode: must be disable, require, verify-ca, or verify-full",
		},
		{
			name: "invalid pool config",
			err:  database.ErrInvalidPoolConfig,
			want: "invalid connection pool configuration",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.want {
				t.Errorf("error message = %q, want %q", tt.err.Error(), tt.want)
			}
		})
	}
}

func TestTransactionErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "transaction failed",
			err:  database.ErrTransactionFailed,
			want: "transaction failed",
		},
		{
			name: "transaction rollback",
			err:  database.ErrTransactionRollback,
			want: "transaction rolled back",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.want {
				t.Errorf("error message = %q, want %q", tt.err.Error(), tt.want)
			}
		})
	}
}

func TestQueryErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "query failed",
			err:  database.ErrQueryFailed,
			want: "query execution failed",
		},
		{
			name: "query timeout",
			err:  database.ErrQueryTimeout,
			want: "query execution timeout",
		},
		{
			name: "context canceled",
			err:  database.ErrContextCanceled,
			want: "operation canceled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.want {
				t.Errorf("error message = %q, want %q", tt.err.Error(), tt.want)
			}
		})
	}
}

func TestErrorUnwrapping(t *testing.T) {
	// Test that errors can be compared using errors.Is
	t.Run("errors.Is works with PostgreSQL errors", func(t *testing.T) {
		if !errors.Is(database.ErrInvalidPostgresConfig, database.ErrInvalidPostgresConfig) {
			t.Error("errors.Is should work with database errors")
		}
	})

	t.Run("errors.Is works with Redis errors", func(t *testing.T) {
		if !errors.Is(database.ErrRedisConnectionFailed, database.ErrRedisConnectionFailed) {
			t.Error("errors.Is should work with database errors")
		}
	})

	t.Run("errors.Is distinguishes between different errors", func(t *testing.T) {
		if errors.Is(database.ErrInvalidPostgresConfig, database.ErrInvalidRedisConfig) {
			t.Error("errors.Is should distinguish between different error types")
		}
	})
}
