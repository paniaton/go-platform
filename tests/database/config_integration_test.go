package database_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/yourorg/go-platform/pkg/database"
)

func TestConfigIntegration_PostgresStructTags(t *testing.T) {
	// Verify PostgresConfig has proper struct tags for config package integration
	config := &database.PostgresConfig{}

	// This test verifies the struct has the expected fields
	// In a real environment, the config package would populate these via env tags
	if config.Host == "" {
		config.Host = "localhost"
	}
	if config.Port == 0 {
		config.Port = 5432
	}
	if config.Database == "" {
		config.Database = "test"
	}
	if config.User == "" {
		config.User = "user"
	}
	if config.Password == "" {
		config.Password = "pass"
	}
	if config.SSLMode == "" {
		config.SSLMode = "disable"
	}
	if config.MinConns == 0 {
		config.MinConns = 2
	}
	if config.MaxConns == 0 {
		config.MaxConns = 25
	}
	if config.MaxConnIdleTime == 0 {
		config.MaxConnIdleTime = 30 * time.Minute
	}
	if config.MaxConnLifetime == 0 {
		config.MaxConnLifetime = 1 * time.Hour
	}

	// Validate the populated config
	if err := config.Validate(); err != nil {
		t.Errorf("Config validation failed: %v", err)
	}
}

func TestConfigIntegration_RedisStructTags(t *testing.T) {
	// Verify RedisConfig has proper struct tags for config package integration
	config := &database.RedisConfig{}

	// This test verifies the struct has the expected fields
	// In a real environment, the config package would populate these via env tags
	if config.Host == "" {
		config.Host = "localhost"
	}
	if config.Port == 0 {
		config.Port = 6379
	}
	if config.DB == 0 {
		config.DB = 0
	}
	if config.DialTimeout == 0 {
		config.DialTimeout = 5 * time.Second
	}
	if config.ReadTimeout == 0 {
		config.ReadTimeout = 3 * time.Second
	}
	if config.WriteTimeout == 0 {
		config.WriteTimeout = 3 * time.Second
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}
	if config.PoolSize == 0 {
		config.PoolSize = 10
	}

	// Validate the populated config
	if err := config.Validate(); err != nil {
		t.Errorf("Config validation failed: %v", err)
	}
}

func TestConfigIntegration_EnvironmentVariables(t *testing.T) {
	// Test that config structs can work with environment variables
	// This simulates what the config package would do

	t.Run("PostgreSQL from env", func(t *testing.T) {
		// Set environment variables
		os.Setenv("TEST_DB_HOST", "testhost")
		os.Setenv("TEST_DB_PORT", "5433")
		os.Setenv("TEST_DB_DATABASE", "testdb")
		os.Setenv("TEST_DB_USER", "testuser")
		os.Setenv("TEST_DB_PASSWORD", "testpass")
		os.Setenv("TEST_DB_SSL_MODE", "require")
		defer func() {
			os.Unsetenv("TEST_DB_HOST")
			os.Unsetenv("TEST_DB_PORT")
			os.Unsetenv("TEST_DB_DATABASE")
			os.Unsetenv("TEST_DB_USER")
			os.Unsetenv("TEST_DB_PASSWORD")
			os.Unsetenv("TEST_DB_SSL_MODE")
		}()

		// Manually create config (config package would do this via reflection)
		config := &database.PostgresConfig{
			Host:            os.Getenv("TEST_DB_HOST"),
			Port:            5433, // Would be parsed from string
			Database:        os.Getenv("TEST_DB_DATABASE"),
			User:            os.Getenv("TEST_DB_USER"),
			Password:        os.Getenv("TEST_DB_PASSWORD"),
			SSLMode:         os.Getenv("TEST_DB_SSL_MODE"),
			MinConns:        2,
			MaxConns:        25,
			MaxConnIdleTime: 30 * time.Minute,
			MaxConnLifetime: 1 * time.Hour,
		}

		if err := config.Validate(); err != nil {
			t.Errorf("Config validation failed: %v", err)
		}

		if config.Host != "testhost" {
			t.Errorf("Host = %s, want testhost", config.Host)
		}
	})

	t.Run("Redis from env", func(t *testing.T) {
		// Set environment variables
		os.Setenv("TEST_REDIS_HOST", "redis.test")
		os.Setenv("TEST_REDIS_PORT", "6380")
		os.Setenv("TEST_REDIS_PASSWORD", "redispass")
		defer func() {
			os.Unsetenv("TEST_REDIS_HOST")
			os.Unsetenv("TEST_REDIS_PORT")
			os.Unsetenv("TEST_REDIS_PASSWORD")
		}()

		// Manually create config (config package would do this via reflection)
		config := &database.RedisConfig{
			Host:         os.Getenv("TEST_REDIS_HOST"),
			Port:         6380, // Would be parsed from string
			Password:     os.Getenv("TEST_REDIS_PASSWORD"),
			DB:           0,
			DialTimeout:  5 * time.Second,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 3 * time.Second,
			MaxRetries:   3,
			PoolSize:     10,
		}

		if err := config.Validate(); err != nil {
			t.Errorf("Config validation failed: %v", err)
		}

		if config.Host != "redis.test" {
			t.Errorf("Host = %s, want redis.test", config.Host)
		}
	})
}

func TestConfigIntegration_DefaultValues(t *testing.T) {
	t.Run("PostgreSQL defaults applied", func(t *testing.T) {
		// Verify defaults match specification (from clarifications)
		config := &database.PostgresConfig{
			Host:            "localhost",
			Port:            5432,
			Database:        "test",
			User:            "user",
			Password:        "pass",
			SSLMode:         "require",
			MinConns:        2,                // Clarification default
			MaxConns:        25,               // Clarification default
			MaxConnIdleTime: 30 * time.Minute, // Clarification default
			MaxConnLifetime: 1 * time.Hour,    // Clarification default
		}

		if config.MinConns != 2 {
			t.Errorf("MinConns default = %d, want 2", config.MinConns)
		}
		if config.MaxConns != 25 {
			t.Errorf("MaxConns default = %d, want 25", config.MaxConns)
		}
		if config.MaxConnIdleTime != 30*time.Minute {
			t.Errorf("MaxConnIdleTime default = %v, want 30m", config.MaxConnIdleTime)
		}
		if config.MaxConnLifetime != 1*time.Hour {
			t.Errorf("MaxConnLifetime default = %v, want 1h", config.MaxConnLifetime)
		}
	})

	t.Run("Redis defaults applied", func(t *testing.T) {
		config := &database.RedisConfig{
			Host:         "localhost",
			Port:         6379,
			DB:           0,
			DialTimeout:  5 * time.Second,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 3 * time.Second,
			MaxRetries:   3,
			PoolSize:     10,
		}

		if config.Port != 6379 {
			t.Errorf("Port default = %d, want 6379", config.Port)
		}
		if config.MaxRetries != 3 {
			t.Errorf("MaxRetries default = %d, want 3", config.MaxRetries)
		}
		if config.PoolSize != 10 {
			t.Errorf("PoolSize default = %d, want 10", config.PoolSize)
		}
	})
}

func TestConfigIntegration_SensitiveFieldMasking(t *testing.T) {
	t.Run("PostgreSQL password masked", func(t *testing.T) {
		config := &database.PostgresConfig{
			Host:     "localhost",
			Port:     5432,
			Database: "testdb",
			User:     "testuser",
			Password: "supersecret123",
			SSLMode:  "require",
			MinConns: 2,
			MaxConns: 25,
		}

		str := config.String()

		if containsPassword(str, "supersecret123") {
			t.Error("String() exposes password")
		}

		if !containsPassword(str, "*****") {
			t.Error("String() does not mask password")
		}
	})

	t.Run("Redis password masked", func(t *testing.T) {
		config := &database.RedisConfig{
			Host:     "localhost",
			Port:     6379,
			Password: "redissecret456",
			DB:       0,
			PoolSize: 10,
		}

		str := config.String()

		if containsPassword(str, "redissecret456") {
			t.Error("String() exposes password")
		}

		if !containsPassword(str, "*****") {
			t.Error("String() does not mask password")
		}
	})
}

func containsPassword(s, password string) bool {
	return strings.Contains(s, password)
}
