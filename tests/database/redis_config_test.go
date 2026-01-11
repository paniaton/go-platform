package database_test

import (
	"strings"
	"testing"
	"time"

	"github.com/yourorg/go-platform/pkg/database"
)

func TestRedisConfig_Validate_MissingFields(t *testing.T) {
	tests := []struct {
		name          string
		config        database.RedisConfig
		shouldError   bool
		errorContains string
	}{
		{
			name: "missing host",
			config: database.RedisConfig{
				Port: 6379,
				DB:   0,
			},
			shouldError:   true,
			errorContains: "host is required",
		},
		{
			name: "all required fields present",
			config: database.RedisConfig{
				Host: "localhost",
				Port: 6379,
				DB:   0,
			},
			shouldError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.shouldError {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.errorContains)
				}
				if !strings.Contains(err.Error(), tt.errorContains) {
					t.Errorf("error %q does not contain %q", err.Error(), tt.errorContains)
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestRedisConfig_Validate_InvalidValues(t *testing.T) {
	tests := []struct {
		name          string
		config        database.RedisConfig
		errorContains string
	}{
		{
			name: "invalid port - zero",
			config: database.RedisConfig{
				Host: "localhost",
				Port: 0,
			},
			errorContains: "port must be between 1 and 65535",
		},
		{
			name: "invalid port - too high",
			config: database.RedisConfig{
				Host: "localhost",
				Port: 70000,
			},
			errorContains: "port must be between 1 and 65535",
		},
		{
			name: "negative database number",
			config: database.RedisConfig{
				Host: "localhost",
				Port: 6379,
				DB:   -1,
			},
			errorContains: "database number cannot be negative",
		},
		{
			name: "negative max retries",
			config: database.RedisConfig{
				Host:       "localhost",
				Port:       6379,
				MaxRetries: -1,
			},
			errorContains: "max_retries cannot be negative",
		},
		{
			name: "negative pool size",
			config: database.RedisConfig{
				Host:     "localhost",
				Port:     6379,
				PoolSize: -1,
			},
			errorContains: "pool_size cannot be negative",
		},
		{
			name: "negative min idle conns",
			config: database.RedisConfig{
				Host:         "localhost",
				Port:         6379,
				MinIdleConns: -1,
			},
			errorContains: "min_idle_conns cannot be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.errorContains)
			}
			if !strings.Contains(err.Error(), tt.errorContains) {
				t.Errorf("error %q does not contain %q", err.Error(), tt.errorContains)
			}
		})
	}
}

func TestRedisConfig_Validate_DefaultValues(t *testing.T) {
	config := database.RedisConfig{
		Host:            "localhost",
		Port:            6379,
		DB:              0,
		DialTimeout:     5 * time.Second,
		ReadTimeout:     3 * time.Second,
		WriteTimeout:    3 * time.Second,
		MaxRetries:      3,
		PoolSize:        10,
		MinIdleConns:    0,
		MaxIdleConns:    0,
		ConnMaxIdleTime: 30 * time.Minute,
	}

	if err := config.Validate(); err != nil {
		t.Errorf("validation failed with default values: %v", err)
	}

	// Verify defaults
	if config.Port != 6379 {
		t.Errorf("Port = %d, want 6379 (Redis default)", config.Port)
	}
	if config.DB != 0 {
		t.Errorf("DB = %d, want 0 (Redis default)", config.DB)
	}
	if config.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want 3", config.MaxRetries)
	}
	if config.PoolSize != 10 {
		t.Errorf("PoolSize = %d, want 10", config.PoolSize)
	}
}

func TestRedisConfig_String_PasswordMasking(t *testing.T) {
	t.Run("with password", func(t *testing.T) {
		config := database.RedisConfig{
			Host:     "localhost",
			Port:     6379,
			Password: "supersecretpassword",
			DB:       0,
			PoolSize: 10,
		}

		str := config.String()

		// Password should be masked
		if strings.Contains(str, "supersecretpassword") {
			t.Error("String() contains unmasked password")
		}

		if !strings.Contains(str, "*****") {
			t.Error("String() does not contain masked password indicator")
		}

		// Other fields should be present
		requiredFields := []string{"localhost", "6379"}
		for _, field := range requiredFields {
			if !strings.Contains(str, field) {
				t.Errorf("String() missing expected field: %s", field)
			}
		}
	})

	t.Run("without password", func(t *testing.T) {
		config := database.RedisConfig{
			Host:     "localhost",
			Port:     6379,
			DB:       0,
			PoolSize: 10,
		}

		str := config.String()

		// Should not contain password field at all
		if strings.Contains(str, "Password") {
			t.Error("String() contains Password field when no password set")
		}
	})
}

func TestRedisConfig_Address(t *testing.T) {
	config := database.RedisConfig{
		Host: "redis.example.com",
		Port: 6380,
	}

	address := config.Address()
	expected := "redis.example.com:6380"

	if address != expected {
		t.Errorf("Address() = %q, want %q", address, expected)
	}
}
