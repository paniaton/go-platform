package database

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisClient wraps redis.Client with additional helpers
type RedisClient struct {
	client *redis.Client
}

// NewRedisClient creates a new Redis client from the provided configuration.
// Returns an error if the configuration is invalid or connection fails.
//
// The client is configured with automatic reconnection and exponential backoff.
// Default settings:
//   - DialTimeout: 5 seconds
//   - ReadTimeout: 3 seconds
//   - WriteTimeout: 3 seconds
//   - MaxRetries: 3
//   - PoolSize: 10
//
// Example usage:
//
//	config := &database.RedisConfig{
//		Host:     "localhost",
//		Port:     6379,
//		Password: "secret",
//		DB:       0,
//	}
//	client, err := database.NewRedisClient(config)
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer client.Close()
func NewRedisClient(config *RedisConfig) (*RedisClient, error) {
	if config == nil {
		return nil, fmt.Errorf("%w: configuration is required", ErrInvalidRedisConfig)
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidRedisConfig, err)
	}

	// Create Redis client with go-redis v9 configuration
	opts := &redis.Options{
		Addr:     config.Address(),
		Password: config.Password,
		DB:       config.DB,

		// Connection timeouts
		DialTimeout:  config.DialTimeout,
		ReadTimeout:  config.ReadTimeout,
		WriteTimeout: config.WriteTimeout,

		// Retry configuration for automatic reconnection
		MaxRetries:      config.MaxRetries,
		MinRetryBackoff: 8 * time.Millisecond,
		MaxRetryBackoff: 512 * time.Millisecond,

		// Connection pool settings
		PoolSize:        config.PoolSize,
		MinIdleConns:    config.MinIdleConns,
		MaxIdleConns:    config.MaxIdleConns,
		ConnMaxIdleTime: config.ConnMaxIdleTime,

		// Health check
		PoolTimeout: 4 * time.Second,
	}

	client := redis.NewClient(opts)

	// Verify connection works with a PING
	ctx, cancel := context.WithTimeout(context.Background(), config.DialTimeout)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("%w: ping failed: %v", ErrRedisConnectionFailed, err)
	}

	return &RedisClient{
		client: client,
	}, nil
}

// Close gracefully closes the Redis client connection.
// This method is idempotent and can be safely called multiple times.
// It's recommended to defer Close() immediately after creating a client:
//
//	client, err := database.NewRedisClient(config)
//	if err != nil {
//		return err
//	}
//	defer client.Close()
func (r *RedisClient) Close() error {
	if r != nil && r.client != nil {
		return r.client.Close()
	}
	return nil
}

// Client returns the underlying redis.Client for direct access when needed.
// This allows advanced users to use go-redis v9 features not exposed by the wrapper.
//
// Example:
//
//	// Use pipelining
//	pipe := client.Client().Pipeline()
//	pipe.Set(ctx, "key1", "value1", 0)
//	pipe.Set(ctx, "key2", "value2", 0)
//	_, err := pipe.Exec(ctx)
func (r *RedisClient) Client() *redis.Client {
	if r == nil {
		return nil
	}
	return r.client
}
