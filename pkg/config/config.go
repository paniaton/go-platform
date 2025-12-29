package config

import "fmt"

// Load loads configuration from file and environment with automatic precedence handling.
//
// The loading process follows this precedence (highest to lowest):
//  1. Environment variables (from `env:"VAR_NAME"` tags)
//  2. YAML file values
//  3. Default values (from `default:"value"` tags)
//
// Example:
//
//	type AppConfig struct {
//	    Port int `yaml:"port" env:"PORT" default:"8080"`
//	}
//
//	cfg, err := config.Load[AppConfig]("config.yaml")
func Load[T any](filename string, opts ...Option[T]) (T, error) {
	loader := newLoader[T](filename)
	loader.applyOptions(opts)
	return loader.load()
}

// Option configures the loader
type Option[T any] func(*Loader[T])

// WithValidator adds custom validation to the configuration loading process.
//
// The validator function is called after all configuration sources have been merged.
// If the validator returns an error, Load will fail with that error.
//
// Example:
//
//	validator := func(cfg AppConfig) error {
//	    if cfg.Port < 1 || cfg.Port > 65535 {
//	        return &config.ValidationError{
//	            Field:   "port",
//	            Value:   cfg.Port,
//	            Message: "port must be between 1 and 65535",
//	        }
//	    }
//	    return nil
//	}
//
//	cfg, err := config.Load("config.yaml", config.WithValidator(validator))
func WithValidator[T any](fn func(T) error) Option[T] {
	return func(l *Loader[T]) {
		l.validator = fn
	}
}

// ValidationError represents a configuration validation error.
//
// It provides structured information about which field failed validation
// and why, making it easier to debug configuration issues.
type ValidationError struct {
	// Field is the name of the configuration field that failed validation
	Field string

	// Value is the actual value that failed validation
	Value interface{}

	// Message is a human-readable description of why validation failed
	Message string
}

// Error returns a formatted error message for the validation error.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s' (value: %v): %s", e.Field, e.Value, e.Message)
}
