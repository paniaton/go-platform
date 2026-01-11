package database_test

import (
	"strings"
	"testing"

	"github.com/yourorg/go-platform/pkg/database"
)

func TestNewRedisClient_InvalidConfig(t *testing.T) {
	tests := []struct {
		name          string
		config        *database.RedisConfig
		errorContains string
	}{
		{
			name:          "nil config",
			config:        nil,
			errorContains: "configuration is required",
		},
		{
			name: "missing host",
			config: &database.RedisConfig{
				Port: 6379,
			},
			errorContains: "host is required",
		},
		{
			name: "invalid port",
			config: &database.RedisConfig{
				Host: "localhost",
				Port: 0,
			},
			errorContains: "port must be between",
		},
		{
			name: "negative database number",
			config: &database.RedisConfig{
				Host: "localhost",
				Port: 6379,
				DB:   -1,
			},
			errorContains: "database number cannot be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := database.NewRedisClient(tt.config)
			if err == nil {
				if client != nil {
					client.Close()
				}
				t.Fatalf("expected error containing %q, got nil", tt.errorContains)
			}
			if !strings.Contains(err.Error(), tt.errorContains) {
				t.Errorf("error %q does not contain %q", err.Error(), tt.errorContains)
			}
			if client != nil {
				t.Error("client should be nil when error is returned")
			}
		})
	}
}

func TestRedisClient_CloseIdempotent(t *testing.T) {
	// Test that Close() can be called multiple times safely
	// This is important for defer statements and error handling

	t.Skip("Requires real Redis connection - tested in integration tests")
}

func TestRedisClient_ClientAccessor(t *testing.T) {
	// Test that Client() returns the underlying redis.Client
	// This allows advanced users to access go-redis features directly

	t.Skip("Requires real Redis connection - tested in integration tests")
}
