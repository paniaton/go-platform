// nolint
package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ConfigWithValidation is a test config with validation requirements
type ConfigWithValidation struct {
	Port     int    `yaml:"port" env:"PORT" default:"8080"`
	Host     string `yaml:"host" env:"HOST"` // Required field (no default)
	MaxConns int    `yaml:"max_conns" env:"MAX_CONNS" default:"100"`
}

// T015: Table-driven tests for validation errors
func TestValidationErrors(t *testing.T) {
	tests := []struct {
		name        string
		yaml        string
		envVars     map[string]string
		wantErr     bool
		errContains string
	}{
		{
			name:    "valid config",
			yaml:    "host: example.com\nport: 8080",
			envVars: map[string]string{},
			wantErr: false,
		},
		{
			name:        "missing required field",
			yaml:        "port: 8080",
			envVars:     map[string]string{},
			wantErr:     true,
			errContains: "host",
		},
		{
			name: "env provides required field",
			yaml: "port: 8080",
			envVars: map[string]string{
				"HOST": "env.example.com",
			},
			wantErr: false,
		},
		{
			name:        "invalid port value",
			yaml:        "host: example.com\nport: -1",
			envVars:     map[string]string{},
			wantErr:     true,
			errContains: "port",
		},
		{
			name:        "port out of range",
			yaml:        "host: example.com\nport: 99999",
			envVars:     map[string]string{},
			wantErr:     true,
			errContains: "port",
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

			// Create validator function
			validator := func(cfg ConfigWithValidation) error {
				if cfg.Host == "" {
					return &ValidationError{
						Field:   "host",
						Value:   cfg.Host,
						Message: "host is required",
					}
				}
				if cfg.Port < 1 || cfg.Port > 65535 {
					return &ValidationError{
						Field:   "port",
						Value:   cfg.Port,
						Message: "port must be between 1 and 65535",
					}
				}
				return nil
			}

			// Load config with validation
			cfg, err := Load(tmpFile.Name(), WithValidator(validator))

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				return
			}

			assert.NoError(t, err)
			assert.NotEmpty(t, cfg.Host)
		})
	}
}

// TestValidationError_Error tests ValidationError error message formatting
func TestValidationError_Error(t *testing.T) {
	err := &ValidationError{
		Field:   "port",
		Value:   -1,
		Message: "port must be positive",
	}

	errMsg := err.Error()
	assert.Contains(t, errMsg, "port")
	assert.Contains(t, errMsg, "port must be positive")
}
