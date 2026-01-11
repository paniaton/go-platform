package database_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yourorg/go-platform/pkg/database"
)

// Benchmark config validation
func BenchmarkPostgresConfigValidate(b *testing.B) {
	config := &database.PostgresConfig{
		Host:            "localhost",
		Port:            5432,
		Database:        "testdb",
		User:            "testuser",
		Password:        "testpass",
		SSLMode:         "require",
		MinConns:        2,
		MaxConns:        25,
		MaxConnIdleTime: 30 * time.Minute,
		MaxConnLifetime: 1 * time.Hour,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = config.Validate()
	}
}

func BenchmarkRedisConfigValidate(b *testing.B) {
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

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = config.Validate()
	}
}

// Benchmark connection string generation
func BenchmarkPostgresConnectionString(b *testing.B) {
	config := &database.PostgresConfig{
		Host:            "localhost",
		Port:            5432,
		Database:        "testdb",
		User:            "testuser",
		Password:        "testpass",
		SSLMode:         "require",
		MinConns:        2,
		MaxConns:        25,
		MaxConnIdleTime: 30 * time.Minute,
		MaxConnLifetime: 1 * time.Hour,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = config.ConnectionString()
	}
}

func BenchmarkRedisAddress(b *testing.B) {
	config := &database.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = config.Address()
	}
}

// Benchmark error enrichment
func BenchmarkEnrichError(b *testing.B) {
	originalErr := errors.New("database error")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = database.EnrichError(originalErr, "SELECT", "fetching user by ID")
	}
}

func BenchmarkEnrichError_NilError(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = database.EnrichError(nil, "SELECT", "context")
	}
}

// Benchmark retry with backoff
func BenchmarkRetryWithBackoff_ImmediateSuccess(b *testing.B) {
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = database.RetryWithBackoff(ctx, 3, 10*time.Millisecond, func() error {
			return nil // Immediate success
		})
	}
}

func BenchmarkRetryWithBackoff_SuccessAfterRetries(b *testing.B) {
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		attempts := 0
		_ = database.RetryWithBackoff(ctx, 3, 1*time.Millisecond, func() error {
			attempts++
			if attempts < 2 {
				return errors.New("temporary error")
			}
			return nil
		})
	}
}

// Benchmark pool statistics calculations
func BenchmarkPoolStats_ConnectionUtilization(b *testing.B) {
	stats := &database.PoolStats{
		AcquiredConns: 5,
		MaxConns:      10,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = stats.ConnectionUtilization()
	}
}

func BenchmarkPoolStats_HealthStatus(b *testing.B) {
	stats := &database.PoolStats{
		AcquiredConns:        5,
		IdleConns:            3,
		MaxConns:             10,
		AcquireCount:         100,
		CanceledAcquireCount: 5,
		AcquireDuration:      1 * time.Second,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = stats.HealthStatus()
	}
}

func BenchmarkPoolStats_AllCalculations(b *testing.B) {
	stats := &database.PoolStats{
		AcquiredConns:        5,
		IdleConns:            3,
		MaxConns:             10,
		TotalConns:           8,
		AcquireCount:         100,
		CanceledAcquireCount: 5,
		AcquireDuration:      1 * time.Second,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = stats.ConnectionUtilization()
		_ = stats.IdlePercentage()
		_ = stats.AvgAcquireTime()
		_ = stats.WaitRatio()
		_ = stats.HealthStatus()
	}
}

// Benchmark config String() methods (with credential masking)
func BenchmarkPostgresConfigString(b *testing.B) {
	config := &database.PostgresConfig{
		Host:     "localhost",
		Port:     5432,
		Database: "testdb",
		User:     "testuser",
		Password: "supersecretpassword123",
		SSLMode:  "require",
		MinConns: 2,
		MaxConns: 25,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = config.String()
	}
}

func BenchmarkRedisConfigString(b *testing.B) {
	config := &database.RedisConfig{
		Host:     "localhost",
		Port:     6379,
		Password: "supersecretredispassword456",
		DB:       0,
		PoolSize: 10,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = config.String()
	}
}
