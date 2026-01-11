package database

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// RedisHealth performs a health check on the Redis client connection.
// Returns nil if healthy, or an error describing the health issue.
//
// This function executes a PING command to verify:
//   - The client can communicate with Redis server
//   - Redis server is responsive
//   - Network connectivity is working
//
// The health check respects context cancellation and timeouts.
// For production use, set a reasonable timeout (e.g., 5 seconds).
//
// Example usage:
//
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//
//	if err := database.RedisHealth(ctx, client.Client()); err != nil {
//		log.Printf("Redis unhealthy: %v", err)
//		// Return 503 Service Unavailable or similar
//	}
func RedisHealth(ctx context.Context, client *redis.Client) error {
	if client == nil {
		return fmt.Errorf("%w: client is nil", ErrRedisHealthCheckFailed)
	}

	// Execute PING command to verify the connection works
	// PING is lightweight and specifically designed for health checks
	pong, err := client.Ping(ctx).Result()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrRedisHealthCheckFailed, err)
	}

	// Redis should respond with "PONG"
	if pong != "PONG" {
		return fmt.Errorf("%w: unexpected PING response: %s", ErrRedisHealthCheckFailed, pong)
	}

	return nil
}
