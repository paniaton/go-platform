package main

import (
	"fmt"
	"log"
	"time"

	"github.com/yourorg/go-platform/pkg/config"
)

// AppConfig represents the application configuration
type AppConfig struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Features FeatureFlags   `yaml:"features"`
}

// ServerConfig holds server-related settings
type ServerConfig struct {
	Port         int           `yaml:"port" env:"SERVER_PORT" default:"8080"`
	Host         string        `yaml:"host" env:"SERVER_HOST" default:"localhost"`
	ReadTimeout  time.Duration `yaml:"read_timeout" default:"30s"`
	WriteTimeout time.Duration `yaml:"write_timeout" default:"30s"`
}

// DatabaseConfig holds database connection settings
type DatabaseConfig struct {
	Host     string `yaml:"host" env:"DB_HOST" default:"localhost"`
	Port     int    `yaml:"port" env:"DB_PORT" default:"5432"`
	Name     string `yaml:"name" env:"DB_NAME" default:"myapp"`
	User     string `yaml:"user" env:"DB_USER" default:"postgres"`
	Password string `yaml:"password" env:"DB_PASSWORD"` // No default for security
}

// FeatureFlags controls feature toggles
type FeatureFlags struct {
	EnableDebug   bool `yaml:"enable_debug" env:"ENABLE_DEBUG" default:"false"`
	EnableMetrics bool `yaml:"enable_metrics" env:"ENABLE_METRICS" default:"true"`
}

func main() {
	fmt.Println("Basic Config Example")
	fmt.Println("====================\n")

	// Example 1: Load with defaults only
	fmt.Println("Example 1: Load with defaults (no config file)")
	cfg1, err := config.Load[AppConfig]("")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	printConfig("Defaults Only", cfg1)

	// Example 2: Load from YAML file
	fmt.Println("\nExample 2: Load from config.yaml")
	cfg2, err := config.Load[AppConfig]("config.yaml")
	if err != nil {
		// If file doesn't exist, that's okay for this example
		fmt.Printf("Note: config.yaml not found, using defaults\n")
		cfg2 = cfg1
	}
	printConfig("From YAML", cfg2)

	// Example 3: Load with validation
	fmt.Println("\nExample 3: Load with validation")
	validator := func(cfg AppConfig) error {
		// Validate port range
		if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
			return &config.ValidationError{
				Field:   "server.port",
				Value:   cfg.Server.Port,
				Message: "port must be between 1 and 65535",
			}
		}

		// Validate database password is set
		if cfg.Database.Password == "" {
			fmt.Println("Warning: Database password not set (use DB_PASSWORD env var)")
		}

		return nil
	}

	cfg3, err := config.Load("config.yaml", config.WithValidator(validator))
	if err != nil {
		log.Fatalf("Validation failed: %v", err)
	}
	printConfig("With Validation", cfg3)

	// Example 4: Environment variable override demo
	fmt.Println("\nExample 4: Environment variable override")
	fmt.Println("Try running with: SERVER_PORT=9090 go run main.go")
	fmt.Printf("Current SERVER_PORT from env: %d\n", cfg3.Server.Port)

	fmt.Println("\n✓ All examples completed successfully!")
}

// printConfig prints configuration in a readable format
func printConfig(title string, cfg AppConfig) {
	fmt.Printf("\n%s:\n", title)
	fmt.Printf("  Server:\n")
	fmt.Printf("    Host:         %s\n", cfg.Server.Host)
	fmt.Printf("    Port:         %d\n", cfg.Server.Port)
	fmt.Printf("    ReadTimeout:  %s\n", cfg.Server.ReadTimeout)
	fmt.Printf("    WriteTimeout: %s\n", cfg.Server.WriteTimeout)
	fmt.Printf("  Database:\n")
	fmt.Printf("    Host:         %s\n", cfg.Database.Host)
	fmt.Printf("    Port:         %d\n", cfg.Database.Port)
	fmt.Printf("    Name:         %s\n", cfg.Database.Name)
	fmt.Printf("    User:         %s\n", cfg.Database.User)
	fmt.Printf("    Password:     %s\n", maskPassword(cfg.Database.Password))
	fmt.Printf("  Features:\n")
	fmt.Printf("    Debug:        %t\n", cfg.Features.EnableDebug)
	fmt.Printf("    Metrics:      %t\n", cfg.Features.EnableMetrics)
}

// maskPassword masks the password for display
func maskPassword(password string) string {
	if password == "" {
		return "(not set)"
	}
	return "********"
}
