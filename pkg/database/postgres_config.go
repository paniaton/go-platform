package database

import (
	"fmt"
	"strings"
	"time"
)

// PostgresConfig holds configuration for PostgreSQL connection pooling.
// Fields can be populated via the platform's config package using struct tags.
type PostgresConfig struct {
	// Connection parameters
	Host     string `env:"HOST" required:"true"`
	Port     int    `env:"PORT" default:"5432"`
	Database string `env:"DATABASE" required:"true"`
	User     string `env:"USER" required:"true"`
	Password string `env:"PASSWORD" required:"true"`

	// SSL configuration
	SSLMode string `env:"SSL_MODE" default:"require"` // disable, require, verify-ca, verify-full

	// Connection pool settings (with defaults from clarifications)
	MinConns        int32         `env:"MIN_CONNS" default:"2"`
	MaxConns        int32         `env:"MAX_CONNS" default:"25"`
	MaxConnIdleTime time.Duration `env:"MAX_CONN_IDLE_TIME" default:"30m"`
	MaxConnLifetime time.Duration `env:"MAX_CONN_LIFETIME" default:"1h"`

	// Optional connection timeouts
	ConnectTimeout time.Duration `env:"CONNECT_TIMEOUT" default:"5s"`
}

// Validate checks that all required fields are set and values are valid.
// Returns an error listing all validation failures.
func (c *PostgresConfig) Validate() error {
	var errors []string

	if c.Host == "" {
		errors = append(errors, "host is required")
	}

	if c.Port <= 0 || c.Port > 65535 {
		errors = append(errors, "port must be between 1 and 65535")
	}

	if c.Database == "" {
		errors = append(errors, "database is required")
	}

	if c.User == "" {
		errors = append(errors, "user is required")
	}

	if c.Password == "" {
		errors = append(errors, "password is required")
	}

	// Validate SSL mode
	validSSLModes := map[string]bool{
		"disable":     true,
		"require":     true,
		"verify-ca":   true,
		"verify-full": true,
	}
	if !validSSLModes[c.SSLMode] {
		errors = append(errors, "SSL mode must be one of: disable, require, verify-ca, verify-full")
	}

	// Validate pool configuration
	if c.MinConns < 0 {
		errors = append(errors, "min_conns cannot be negative")
	}

	if c.MaxConns < 1 {
		errors = append(errors, "max_conns must be at least 1")
	}

	if c.MinConns > c.MaxConns {
		errors = append(errors, "min_conns cannot be greater than max_conns")
	}

	if len(errors) > 0 {
		return fmt.Errorf("configuration validation failed: %s", strings.Join(errors, "; "))
	}

	return nil
}

// String returns a string representation with password masked for logging.
// This prevents sensitive credentials from appearing in logs.
func (c *PostgresConfig) String() string {
	return fmt.Sprintf("PostgresConfig{Host:%s, Port:%d, Database:%s, User:%s, Password:*****, SSLMode:%s, MinConns:%d, MaxConns:%d}",
		c.Host, c.Port, c.Database, c.User, c.SSLMode, c.MinConns, c.MaxConns)
}

// ConnectionString builds a PostgreSQL connection string from the configuration.
// The password is included in the connection string but should never be logged.
func (c *PostgresConfig) ConnectionString() string {
	return fmt.Sprintf("host=%s port=%d dbname=%s user=%s password=%s sslmode=%s connect_timeout=%d",
		c.Host,
		c.Port,
		c.Database,
		c.User,
		c.Password,
		c.SSLMode,
		int(c.ConnectTimeout.Seconds()),
	)
}
