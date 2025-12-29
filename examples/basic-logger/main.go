package main

import (
	"context"
	"os"
	"time"

	"github.com/yourorg/go-platform/pkg/logger"
)

func main() {
	// Create a logger with INFO level
	log := logger.New(logger.Config{
		Level:  logger.LevelInfo,
		Output: os.Stdout,
	})

	log.Info("=== Basic Logger Examples ===")

	// Example 1: Simple logging with different levels
	example1(log)

	// Example 2: Structured logging with fields
	example2(log)

	// Example 3: Child loggers with persistent context
	example3(log)

	// Example 4: Contextual logging with correlation IDs
	example4(log)

	// Example 5: Error logging with context
	example5(log)

	log.Info("=== Examples Complete ===")
}

// Example 1: Simple logging with different levels
func example1(log *logger.Logger) {
	log.Info("--- Example 1: Log Levels ---")

	// These won't appear because we configured LevelInfo
	log.Debug("This is a debug message (filtered out)")

	// These will appear
	log.Info("Application started successfully")
	log.Warn("This is a warning message")
	log.Error("This is an error message (not a real error)")
}

// Example 2: Structured logging with fields
func example2(log *logger.Logger) {
	log.Info("--- Example 2: Structured Fields ---")

	// Log with string fields
	log.Info("user logged in",
		"user_id", "usr_12345",
		"email", "john@example.com",
		"method", "oauth",
	)

	// Log with mixed types
	log.Info("request processed",
		"path", "/api/users",
		"method", "GET",
		"status", 200,
		"duration_ms", 45,
		"cache_hit", true,
	)

	// Log with nested data
	log.Info("database query",
		"query", "SELECT * FROM users WHERE id = ?",
		"params", []string{"12345"},
		"rows_affected", 1,
		"execution_time_ms", 12.5,
	)
}

// Example 3: Child loggers with persistent context
func example3(log *logger.Logger) {
	log.Info("--- Example 3: Child Loggers ---")

	// Create a child logger for a specific request
	requestLog := log.With(
		"request_id", "req-789",
		"user_id", "usr-456",
		"endpoint", "/api/orders",
	)

	// All logs from requestLog will include request_id, user_id, and endpoint
	requestLog.Info("request received")
	requestLog.Info("validating input")
	requestLog.Info("executing business logic")
	requestLog.Info("response sent", "status", 201, "duration_ms", 156)

	// Create another child logger for different context
	jobLog := log.With(
		"job_id", "job-321",
		"job_type", "email_campaign",
	)

	jobLog.Info("job started", "recipients", 1000)
	jobLog.Info("job progress", "sent", 500, "failed", 2)
	jobLog.Info("job completed", "total_sent", 998, "total_failed", 2)
}

// Example 4: Contextual logging with correlation IDs
func example4(log *logger.Logger) {
	log.Info("--- Example 4: Context Values ---")

	// Create context with correlation ID (common in distributed systems)
	ctx := context.WithValue(context.Background(), "correlation_id", "corr-abc123")

	// Logger automatically extracts correlation_id from context
	log.InfoContext(ctx, "processing distributed request")
	log.InfoContext(ctx, "calling external service", "service", "payment-api")
	log.InfoContext(ctx, "received response", "status", "success")

	// You can also add request_id to context
	ctx = context.WithValue(ctx, "request_id", "req-xyz789")
	log.InfoContext(ctx, "both correlation_id and request_id are included")
}

// Example 5: Error logging with context
func example5(log *logger.Logger) {
	log.Info("--- Example 5: Error Logging ---")

	// Simulate an error scenario
	err := processPayment("pay_123", 99.99)
	if err != nil {
		log.Error("payment processing failed",
			"payment_id", "pay_123",
			"amount", 99.99,
			"error", err.Error(),
			"retry_count", 3,
			"last_attempt", time.Now().Format(time.RFC3339),
		)
	}

	// Error with context
	ctx := context.WithValue(context.Background(), "correlation_id", "corr-error123")
	err = validateInput("invalid_data")
	if err != nil {
		log.ErrorContext(ctx, "validation failed",
			"input", "invalid_data",
			"error", err.Error(),
			"validation_rule", "must be alphanumeric",
		)
	}
}

// Helper functions for examples

func processPayment(paymentID string, amount float64) error {
	// Simulate a payment error
	return &PaymentError{
		PaymentID: paymentID,
		Amount:    amount,
		Reason:    "insufficient funds",
	}
}

type PaymentError struct {
	PaymentID string
	Amount    float64
	Reason    string
}

func (e *PaymentError) Error() string {
	return e.Reason
}

func validateInput(input string) error {
	// Simulate validation error
	if input == "invalid_data" {
		return &ValidationError{
			Field: "data",
			Value: input,
			Rule:  "must be alphanumeric",
		}
	}
	return nil
}

type ValidationError struct {
	Field string
	Value string
	Rule  string
}

func (e *ValidationError) Error() string {
	return e.Rule
}
