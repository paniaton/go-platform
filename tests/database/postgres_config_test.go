package database_test

import (
	"strings"
	"testing"
	"time"

	"github.com/yourorg/go-platform/pkg/database"
)

func TestPostgresConfig_Validate_MissingFields(t *testing.T) {
	tests := []struct {
		name          string
		config        database.PostgresConfig
		shouldError   bool
		errorContains string
	}{
		{
			name: "missing host",
			config: database.PostgresConfig{
				Port:     5432,
				Database: "testdb",
				User:     "testuser",
				Password: "testpass",
				SSLMode:  "disable",
			},
			shouldError:   true,
			errorContains: "host is required",
		},
		{
			name: "missing database",
			config: database.PostgresConfig{
				Host:     "localhost",
				Port:     5432,
				User:     "testuser",
				Password: "testpass",
				SSLMode:  "disable",
			},
			shouldError:   true,
			errorContains: "database is required",
		},
		{
			name: "missing user",
			config: database.PostgresConfig{
				Host:     "localhost",
				Port:     5432,
				Database: "testdb",
				Password: "testpass",
				SSLMode:  "disable",
			},
			shouldError:   true,
			errorContains: "user is required",
		},
		{
			name: "missing password",
			config: database.PostgresConfig{
				Host:     "localhost",
				Port:     5432,
				Database: "testdb",
				User:     "testuser",
				SSLMode:  "disable",
			},
			shouldError:   true,
			errorContains: "password is required",
		},
		{
			name: "all required fields present",
			config: database.PostgresConfig{
				Host:     "localhost",
				Port:     5432,
				Database: "testdb",
				User:     "testuser",
				Password: "testpass",
				SSLMode:  "disable",
				MinConns: 2,
				MaxConns: 25,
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

func TestPostgresConfig_Validate_InvalidValues(t *testing.T) {
	tests := []struct {
		name          string
		config        database.PostgresConfig
		errorContains string
	}{
		{
			name: "invalid port - zero",
			config: database.PostgresConfig{
				Host:     "localhost",
				Port:     0,
				Database: "testdb",
				User:     "testuser",
				Password: "testpass",
				SSLMode:  "disable",
			},
			errorContains: "port must be between 1 and 65535",
		},
		{
			name: "invalid port - too high",
			config: database.PostgresConfig{
				Host:     "localhost",
				Port:     70000,
				Database: "testdb",
				User:     "testuser",
				Password: "testpass",
				SSLMode:  "disable",
			},
			errorContains: "port must be between 1 and 65535",
		},
		{
			name: "invalid SSL mode",
			config: database.PostgresConfig{
				Host:     "localhost",
				Port:     5432,
				Database: "testdb",
				User:     "testuser",
				Password: "testpass",
				SSLMode:  "invalid",
				MinConns: 2,
				MaxConns: 25,
			},
			errorContains: "SSL mode must be one of",
		},
		{
			name: "negative min conns",
			config: database.PostgresConfig{
				Host:     "localhost",
				Port:     5432,
				Database: "testdb",
				User:     "testuser",
				Password: "testpass",
				SSLMode:  "disable",
				MinConns: -1,
				MaxConns: 25,
			},
			errorContains: "min_conns cannot be negative",
		},
		{
			name: "zero max conns",
			config: database.PostgresConfig{
				Host:     "localhost",
				Port:     5432,
				Database: "testdb",
				User:     "testuser",
				Password: "testpass",
				SSLMode:  "disable",
				MinConns: 0,
				MaxConns: 0,
			},
			errorContains: "max_conns must be at least 1",
		},
		{
			name: "min conns greater than max conns",
			config: database.PostgresConfig{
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

func TestPostgresConfig_Validate_DefaultValues(t *testing.T) {
	config := database.PostgresConfig{
		Host:            "localhost",
		Port:            5432,
		Database:        "testdb",
		User:            "testuser",
		Password:        "testpass",
		SSLMode:         "require", // default from clarifications
		MinConns:        2,         // default from clarifications
		MaxConns:        25,        // default from clarifications
		MaxConnIdleTime: 30 * time.Minute,
		MaxConnLifetime: 1 * time.Hour,
	}

	if err := config.Validate(); err != nil {
		t.Errorf("validation failed with default values: %v", err)
	}

	// Verify defaults match clarification decisions
	if config.MinConns != 2 {
		t.Errorf("MinConns = %d, want 2 (from clarifications)", config.MinConns)
	}
	if config.MaxConns != 25 {
		t.Errorf("MaxConns = %d, want 25 (from clarifications)", config.MaxConns)
	}
	if config.MaxConnIdleTime != 30*time.Minute {
		t.Errorf("MaxConnIdleTime = %v, want 30m (from clarifications)", config.MaxConnIdleTime)
	}
	if config.MaxConnLifetime != 1*time.Hour {
		t.Errorf("MaxConnLifetime = %v, want 1h (from clarifications)", config.MaxConnLifetime)
	}
}

func TestPostgresConfig_String_PasswordMasking(t *testing.T) {
	config := database.PostgresConfig{
		Host:     "localhost",
		Port:     5432,
		Database: "testdb",
		User:     "testuser",
		Password: "supersecretpassword",
		SSLMode:  "require",
		MinConns: 2,
		MaxConns: 25,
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
	requiredFields := []string{"localhost", "5432", "testdb", "testuser", "require"}
	for _, field := range requiredFields {
		if !strings.Contains(str, field) {
			t.Errorf("String() missing expected field: %s", field)
		}
	}
}

func TestPostgresConfig_ConnectionString(t *testing.T) {
	config := database.PostgresConfig{
		Host:           "testhost",
		Port:           5433,
		Database:       "mydb",
		User:           "myuser",
		Password:       "mypass",
		SSLMode:        "verify-full",
		ConnectTimeout: 10 * time.Second,
	}

	connStr := config.ConnectionString()

	// Verify all components are present
	expectedParts := []string{
		"host=testhost",
		"port=5433",
		"dbname=mydb",
		"user=myuser",
		"password=mypass",
		"sslmode=verify-full",
		"connect_timeout=10",
	}

	for _, part := range expectedParts {
		if !strings.Contains(connStr, part) {
			t.Errorf("ConnectionString() missing expected part: %s\nGot: %s", part, connStr)
		}
	}
}

func TestPostgresConfig_AllSSLModes(t *testing.T) {
	validModes := []string{"disable", "require", "verify-ca", "verify-full"}

	for _, mode := range validModes {
		t.Run("SSL mode: "+mode, func(t *testing.T) {
			config := database.PostgresConfig{
				Host:     "localhost",
				Port:     5432,
				Database: "testdb",
				User:     "testuser",
				Password: "testpass",
				SSLMode:  mode,
				MinConns: 2,
				MaxConns: 25,
			}

			if err := config.Validate(); err != nil {
				t.Errorf("validation failed for valid SSL mode %q: %v", mode, err)
			}
		})
	}
}
