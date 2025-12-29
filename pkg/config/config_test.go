// nolint
package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestConfig represents a test configuration structure
type TestConfig struct {
	Port    int           `yaml:"port" env:"TEST_PORT" default:"8080"`
	Host    string        `yaml:"host" env:"TEST_HOST" default:"localhost"`
	Timeout time.Duration `yaml:"timeout" env:"TEST_TIMEOUT" default:"30s"`
	Debug   bool          `yaml:"debug" env:"TEST_DEBUG" default:"false"`
}

// T011: Contract test for config.Load() API
func TestLoad_Contract(t *testing.T) {
	// Create a temporary YAML file
	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	assert.NoError(t, err)
	defer os.Remove(tmpFile.Name())

	content := `
port: 9090
host: example.com
timeout: 60s
debug: true
`
	_, err = tmpFile.WriteString(content)
	assert.NoError(t, err)
	tmpFile.Close()

	// Test Load function
	cfg, err := Load[TestConfig](tmpFile.Name())
	assert.NoError(t, err)
	assert.Equal(t, 9090, cfg.Port)
	assert.Equal(t, "example.com", cfg.Host)
	assert.Equal(t, 60*time.Second, cfg.Timeout)
	assert.True(t, cfg.Debug)
}

// T014: Table-driven tests for default value application
func TestLoad_DefaultValues(t *testing.T) {
	tests := []struct {
		name     string
		yaml     string
		expected TestConfig
	}{
		{
			name: "all defaults",
			yaml: "",
			expected: TestConfig{
				Port:    8080,
				Host:    "localhost",
				Timeout: 30 * time.Second,
				Debug:   false,
			},
		},
		{
			name: "partial override",
			yaml: "port: 3000",
			expected: TestConfig{
				Port:    3000,
				Host:    "localhost", // default
				Timeout: 30 * time.Second,
				Debug:   false,
			},
		},
		{
			name: "all overrides",
			yaml: `
port: 5000
host: custom.com
timeout: 90s
debug: true
`,
			expected: TestConfig{
				Port:    5000,
				Host:    "custom.com",
				Timeout: 90 * time.Second,
				Debug:   true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temp file
			tmpFile, err := os.CreateTemp("", "config-*.yaml")
			assert.NoError(t, err)
			defer os.Remove(tmpFile.Name())

			if tt.yaml != "" {
				_, err = tmpFile.WriteString(tt.yaml)
				assert.NoError(t, err)
			}
			tmpFile.Close()

			// Load and verify
			cfg, err := Load[TestConfig](tmpFile.Name())
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, cfg)
		})
	}
}

// T016: Benchmark test for config loading (target: <100ms for 1000 settings)
func BenchmarkLoad(b *testing.B) {
	// Create a config file
	tmpFile, err := os.CreateTemp("", "config-bench-*.yaml")
	if err != nil {
		b.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	// Write minimal config
	content := `
port: 8080
host: localhost
timeout: 30s
debug: false
`
	if _, err := tmpFile.WriteString(content); err != nil {
		b.Fatal(err)
	}
	tmpFile.Close()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, err := Load[TestConfig](tmpFile.Name())
		if err != nil {
			b.Fatal(err)
		}
	}
}
