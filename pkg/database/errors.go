package database

import "errors"

// PostgreSQL connection errors
var (
	// ErrInvalidPostgresConfig indicates the PostgreSQL configuration is invalid or incomplete
	ErrInvalidPostgresConfig = errors.New("invalid PostgreSQL configuration")

	// ErrPostgresConnectionFailed indicates failure to establish PostgreSQL connection
	ErrPostgresConnectionFailed = errors.New("failed to connect to PostgreSQL")

	// ErrPostgresPoolClosed indicates an operation was attempted on a closed connection pool
	ErrPostgresPoolClosed = errors.New("PostgreSQL connection pool is closed")

	// ErrPostgresHealthCheckFailed indicates the PostgreSQL health check failed
	ErrPostgresHealthCheckFailed = errors.New("PostgreSQL health check failed")
)

// Redis connection errors
var (
	// ErrInvalidRedisConfig indicates the Redis configuration is invalid or incomplete
	ErrInvalidRedisConfig = errors.New("invalid Redis configuration")

	// ErrRedisConnectionFailed indicates failure to establish Redis connection
	ErrRedisConnectionFailed = errors.New("failed to connect to Redis")

	// ErrRedisClientClosed indicates an operation was attempted on a closed client
	ErrRedisClientClosed = errors.New("Redis client is closed")

	// ErrRedisHealthCheckFailed indicates the Redis health check failed
	ErrRedisHealthCheckFailed = errors.New("Redis health check failed")
)

// Configuration validation errors
var (
	// ErrMissingHost indicates the host field is required but not provided
	ErrMissingHost = errors.New("missing required field: host")

	// ErrMissingPort indicates the port field is required but not provided
	ErrMissingPort = errors.New("missing required field: port")

	// ErrMissingDatabase indicates the database field is required but not provided
	ErrMissingDatabase = errors.New("missing required field: database")

	// ErrMissingUser indicates the user field is required but not provided
	ErrMissingUser = errors.New("missing required field: user")

	// ErrMissingPassword indicates the password field is required but not provided
	ErrMissingPassword = errors.New("missing required field: password")

	// ErrInvalidSSLMode indicates the provided SSL mode is not valid
	ErrInvalidSSLMode = errors.New("invalid SSL mode: must be disable, require, verify-ca, or verify-full")

	// ErrInvalidPoolConfig indicates connection pool configuration parameters are invalid
	ErrInvalidPoolConfig = errors.New("invalid connection pool configuration")
)

// Transaction errors
var (
	// ErrTransactionFailed indicates a transaction operation failed
	ErrTransactionFailed = errors.New("transaction failed")

	// ErrTransactionRollback indicates a transaction was rolled back
	ErrTransactionRollback = errors.New("transaction rolled back")
)

// Query execution errors
var (
	// ErrQueryFailed indicates a database query failed to execute
	ErrQueryFailed = errors.New("query execution failed")

	// ErrQueryTimeout indicates a query exceeded its timeout
	ErrQueryTimeout = errors.New("query execution timeout")

	// ErrContextCanceled indicates the operation was canceled via context
	ErrContextCanceled = errors.New("operation canceled")

	// ErrBulkInsertFailed indicates a bulk insert operation failed
	ErrBulkInsertFailed = errors.New("bulk insert failed")
)
