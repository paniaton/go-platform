package database

import (
	"fmt"
	"strings"
	"time"
)

// RedisConfig holds configuration for Redis client connections.
// Fields can be populated via the platform's config package using struct tags.
type RedisConfig struct {
	// Connection parameters
	Host     string `env:"HOST" required:"true"`
	Port     int    `env:"PORT" default:"6379"`
	Password string `env:"PASSWORD"`
	DB       int    `env:"DB" default:"0"`

	// Connection timeouts and retry settings
	DialTimeout  time.Duration `env:"DIAL_TIMEOUT" default:"5s"`
	ReadTimeout  time.Duration `env:"READ_TIMEOUT" default:"3s"`
	WriteTimeout time.Duration `env:"WRITE_TIMEOUT" default:"3s"`
	MaxRetries   int           `env:"MAX_RETRIES" default:"3"`

	// Connection pool settings
	PoolSize        int           `env:"POOL_SIZE" default:"10"`
	MinIdleConns    int           `env:"MIN_IDLE_CONNS" default:"0"`
	MaxIdleConns    int           `env:"MAX_IDLE_CONNS" default:"0"`
	ConnMaxIdleTime time.Duration `env:"CONN_MAX_IDLE_TIME" default:"30m"`
}

// Validate checks that all required fields are set and values are valid.
// Returns an error listing all validation failures.
func (c *RedisConfig) Validate() error {
	var errors []string

	if c.Host == "" {
		errors = append(errors, "host is required")
	}

	if c.Port <= 0 || c.Port > 65535 {
		errors = append(errors, "port must be between 1 and 65535")
	}

	if c.DB < 0 {
		errors = append(errors, "database number cannot be negative")
	}

	if c.MaxRetries < 0 {
		errors = append(errors, "max_retries cannot be negative")
	}

	if c.PoolSize < 0 {
		errors = append(errors, "pool_size cannot be negative")
	}

	if c.MinIdleConns < 0 {
		errors = append(errors, "min_idle_conns cannot be negative")
	}

	if len(errors) > 0 {
		return fmt.Errorf("configuration validation failed: %s", strings.Join(errors, "; "))
	}

	return nil
}

// String returns a string representation with password masked for logging.
// This prevents sensitive credentials from appearing in logs.
func (c *RedisConfig) String() string {
	if c.Password != "" {
		return fmt.Sprintf("RedisConfig{Host:%s, Port:%d, DB:%d, Password:*****, PoolSize:%d}",
			c.Host, c.Port, c.DB, c.PoolSize)
	}
	return fmt.Sprintf("RedisConfig{Host:%s, Port:%d, DB:%d, PoolSize:%d}",
		c.Host, c.Port, c.DB, c.PoolSize)
}

// Address returns the Redis server address in host:port format.
func (c *RedisConfig) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
