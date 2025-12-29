package logger

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
)

// T030: Contract test for logger.New() API
func TestNew_Contract(t *testing.T) {
	buf := &bytes.Buffer{}

	log := New(Config{
		Level:  LevelInfo,
		Output: buf,
	})

	assert.NotNil(t, log)

	// Test basic logging
	log.Info("test message", "key", "value")

	// Verify JSON output
	output := buf.String()
	assert.Contains(t, output, "test message")
	assert.Contains(t, output, "INFO")
}

// T032: Table-driven tests for structured field logging
func TestStructuredFieldLogging(t *testing.T) {
	tests := []struct {
		name         string
		logFunc      func(*Logger)
		expectedMsg  string
		expectedKeys map[string]interface{}
	}{
		{
			name: "info with single field",
			logFunc: func(l *Logger) {
				l.Info("user login", "user_id", "12345")
			},
			expectedMsg: "user login",
			expectedKeys: map[string]interface{}{
				"user_id": "12345",
			},
		},
		{
			name: "error with multiple fields",
			logFunc: func(l *Logger) {
				l.Error("operation failed", "error", "timeout", "duration", "30s")
			},
			expectedMsg: "operation failed",
			expectedKeys: map[string]interface{}{
				"error":    "timeout",
				"duration": "30s",
			},
		},
		{
			name: "info with numeric fields",
			logFunc: func(l *Logger) {
				l.Info("request processed", "status", 200, "bytes", 1024)
			},
			expectedMsg: "request processed",
			expectedKeys: map[string]interface{}{
				"status": float64(200), // JSON unmarshals numbers as float64
				"bytes":  float64(1024),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			log := New(Config{
				Level:  LevelDebug,
				Output: buf,
			})

			tt.logFunc(log)

			// Parse JSON output
			var logEntry map[string]interface{}
			err := json.Unmarshal(buf.Bytes(), &logEntry)
			assert.NoError(t, err)

			// Verify message
			assert.Equal(t, tt.expectedMsg, logEntry["msg"])

			// Verify structured fields
			for key, expectedValue := range tt.expectedKeys {
				assert.Equal(t, expectedValue, logEntry[key], "field %s mismatch", key)
			}
		})
	}
}

// T034: Table-driven tests for JSON output format validation
func TestJSONOutputFormat(t *testing.T) {
	buf := &bytes.Buffer{}
	log := New(Config{
		Level:  LevelInfo,
		Output: buf,
	})

	log.Info("test message", "key1", "value1", "key2", 123)

	// Verify it's valid JSON
	var logEntry map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &logEntry)
	assert.NoError(t, err)

	// Verify required fields exist
	assert.Contains(t, logEntry, "time")
	assert.Contains(t, logEntry, "level")
	assert.Contains(t, logEntry, "msg")

	// Verify level is correct
	assert.Equal(t, "INFO", logEntry["level"])

	// Verify message
	assert.Equal(t, "test message", logEntry["msg"])

	// Verify custom fields
	assert.Equal(t, "value1", logEntry["key1"])
	assert.Equal(t, float64(123), logEntry["key2"])
}

// T035: Benchmark test for logging throughput (target: 10,000 msgs/sec)
func BenchmarkLoggerInfo(b *testing.B) {
	log := New(Config{
		Level:  LevelInfo,
		Output: io.Discard, // Discard output for pure logging performance
	})

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		log.Info("benchmark message", "iteration", i, "data", "test")
	}
}

// Additional test: Verify With() method creates logger with context fields
func TestWith_ContextFields(t *testing.T) {
	buf := &bytes.Buffer{}
	log := New(Config{
		Level:  LevelInfo,
		Output: buf,
	})

	// Create logger with context fields
	contextLog := log.With("component", "http-server", "version", "1.0")

	contextLog.Info("request received")

	// Parse JSON
	var logEntry map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &logEntry)
	assert.NoError(t, err)

	// Verify context fields are included
	assert.Equal(t, "http-server", logEntry["component"])
	assert.Equal(t, "1.0", logEntry["version"])
	assert.Equal(t, "request received", logEntry["msg"])
}
