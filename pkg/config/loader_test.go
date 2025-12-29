// nolint
package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

// T012: Table-driven tests for YAML parsing
func TestYAMLParsing(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr bool
		check   func(*testing.T, TestConfig)
	}{
		{
			name: "valid yaml",
			yaml: "port: 3000\nhost: test.com",
			check: func(t *testing.T, cfg TestConfig) {
				assert.Equal(t, 3000, cfg.Port)
				assert.Equal(t, "test.com", cfg.Host)
			},
		},
		{
			name:    "invalid yaml",
			yaml:    "port: [invalid\nstructure",
			wantErr: true,
		},
		{
			name: "empty yaml",
			yaml: "",
			check: func(t *testing.T, cfg TestConfig) {
				// Should get defaults
				assert.Equal(t, 8080, cfg.Port)
				assert.Equal(t, "localhost", cfg.Host)
			},
		},
		{
			name: "yaml with comments",
			yaml: `
# Server configuration
port: 4000  # Port number
host: example.com  # Hostname
`,
			check: func(t *testing.T, cfg TestConfig) {
				assert.Equal(t, 4000, cfg.Port)
				assert.Equal(t, "example.com", cfg.Host)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temp file
			tmpFile, err := os.CreateTemp("", "yaml-*.yaml")
			assert.NoError(t, err)
			defer os.Remove(tmpFile.Name())

			_, err = tmpFile.WriteString(tt.yaml)
			assert.NoError(t, err)
			tmpFile.Close()

			// Load config
			cfg, err := Load[TestConfig](tmpFile.Name())

			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			if tt.check != nil {
				tt.check(t, cfg)
			}
		})
	}
}

// T013: Table-driven tests for environment variable override
func TestEnvironmentVariableOverride(t *testing.T) {
	tests := []struct {
		name     string
		yaml     string
		envVars  map[string]string
		expected TestConfig
	}{
		{
			name: "env overrides yaml",
			yaml: "port: 8080",
			envVars: map[string]string{
				"TEST_PORT": "9090",
			},
			expected: TestConfig{
				Port:    9090,
				Host:    "localhost", // default
				Timeout: 30000000000, // 30s in nanoseconds
				Debug:   false,
			},
		},
		{
			name: "env overrides defaults",
			yaml: "",
			envVars: map[string]string{
				"TEST_HOST": "env.example.com",
			},
			expected: TestConfig{
				Port:    8080, // default
				Host:    "env.example.com",
				Timeout: 30000000000,
				Debug:   false,
			},
		},
		{
			name: "multiple env overrides",
			yaml: "port: 8080\nhost: yaml.com",
			envVars: map[string]string{
				"TEST_PORT":  "7070",
				"TEST_HOST":  "env.com",
				"TEST_DEBUG": "true",
			},
			expected: TestConfig{
				Port:    7070,
				Host:    "env.com",
				Timeout: 30000000000,
				Debug:   true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set environment variables
			for key, value := range tt.envVars {
				os.Setenv(key, value)
				defer os.Unsetenv(key)
			}

			// Create temp file
			tmpFile, err := os.CreateTemp("", "config-*.yaml")
			assert.NoError(t, err)
			defer os.Remove(tmpFile.Name())

			if tt.yaml != "" {
				_, err = tmpFile.WriteString(tt.yaml)
				assert.NoError(t, err)
			}
			tmpFile.Close()

			// Load config
			cfg, err := Load[TestConfig](tmpFile.Name())
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, cfg)
		})
	}
}
