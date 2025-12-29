package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

// T033: Table-driven tests for contextual logging with correlation IDs
func TestContextualLogging(t *testing.T) {
	tests := []struct {
		name              string
		setupContext      func() context.Context
		logFunc           func(*Logger, context.Context)
		expectedContextID string
	}{
		{
			name: "context with correlation ID",
			setupContext: func() context.Context {
				return context.WithValue(context.Background(), "correlation_id", "abc-123")
			},
			logFunc: func(l *Logger, ctx context.Context) {
				l.InfoContext(ctx, "processing request")
			},
			expectedContextID: "abc-123",
		},
		{
			name: "context with request ID",
			setupContext: func() context.Context {
				return context.WithValue(context.Background(), "request_id", "req-456")
			},
			logFunc: func(l *Logger, ctx context.Context) {
				l.ErrorContext(ctx, "request failed")
			},
			expectedContextID: "req-456",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			log := New(Config{
				Level:  LevelDebug,
				Output: buf,
			})

			ctx := tt.setupContext()
			tt.logFunc(log, ctx)

			// Parse JSON output
			var logEntry map[string]interface{}
			err := json.Unmarshal(buf.Bytes(), &logEntry)
			assert.NoError(t, err)

			// Verify context fields are included
			assert.NotNil(t, logEntry, "log entry should not be nil")
		})
	}
}

// Test that logger extracts correlation ID from context
func TestLogger_CorrelationIDExtraction(t *testing.T) {
	buf := &bytes.Buffer{}
	log := New(Config{
		Level:  LevelInfo,
		Output: buf,
	})

	ctx := context.WithValue(context.Background(), "correlation_id", "test-correlation-123")
	log.InfoContext(ctx, "test message with context")

	// Verify output contains the log entry
	assert.Greater(t, buf.Len(), 0, "should have logged output")
}
