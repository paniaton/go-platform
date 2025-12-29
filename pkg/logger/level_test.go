package logger

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

// T031: Table-driven tests for log level filtering
func TestLogLevelFiltering(t *testing.T) {
	tests := []struct {
		name          string
		configLevel   Level
		logCalls      func(*Logger)
		expectedCount int
		expectedLevels []string
	}{
		{
			name:        "debug level shows all messages",
			configLevel: LevelDebug,
			logCalls: func(l *Logger) {
				l.Debug("debug msg")
				l.Info("info msg")
				l.Warn("warn msg")
				l.Error("error msg")
			},
			expectedCount:  4,
			expectedLevels: []string{"DEBUG", "INFO", "WARN", "ERROR"},
		},
		{
			name:        "info level filters debug",
			configLevel: LevelInfo,
			logCalls: func(l *Logger) {
				l.Debug("debug msg")
				l.Info("info msg")
				l.Warn("warn msg")
				l.Error("error msg")
			},
			expectedCount:  3,
			expectedLevels: []string{"INFO", "WARN", "ERROR"},
		},
		{
			name:        "warn level filters debug and info",
			configLevel: LevelWarn,
			logCalls: func(l *Logger) {
				l.Debug("debug msg")
				l.Info("info msg")
				l.Warn("warn msg")
				l.Error("error msg")
			},
			expectedCount:  2,
			expectedLevels: []string{"WARN", "ERROR"},
		},
		{
			name:        "error level filters all but error",
			configLevel: LevelError,
			logCalls: func(l *Logger) {
				l.Debug("debug msg")
				l.Info("info msg")
				l.Warn("warn msg")
				l.Error("error msg")
			},
			expectedCount:  1,
			expectedLevels: []string{"ERROR"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			log := New(Config{
				Level:  tt.configLevel,
				Output: buf,
			})

			tt.logCalls(log)

			// Count log entries
			lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
			actualCount := 0
			for _, line := range lines {
				if len(line) > 0 {
					actualCount++
				}
			}

			assert.Equal(t, tt.expectedCount, actualCount, "unexpected number of log entries")

			// Verify levels
			for i, line := range lines {
				if len(line) == 0 {
					continue
				}

				var logEntry map[string]interface{}
				err := json.Unmarshal(line, &logEntry)
				assert.NoError(t, err)

				if i < len(tt.expectedLevels) {
					assert.Equal(t, tt.expectedLevels[i], logEntry["level"])
				}
			}
		})
	}
}

// Test level constants are correctly ordered
func TestLevelConstants(t *testing.T) {
	assert.True(t, LevelDebug < LevelInfo)
	assert.True(t, LevelInfo < LevelWarn)
	assert.True(t, LevelWarn < LevelError)
}

// Test level string representation
func TestLevelString(t *testing.T) {
	tests := []struct {
		level    Level
		expected string
	}{
		{LevelDebug, "DEBUG"},
		{LevelInfo, "INFO"},
		{LevelWarn, "WARN"},
		{LevelError, "ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.level.String())
		})
	}
}
