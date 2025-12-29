package config

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

// Loader loads configuration from multiple sources with precedence
type Loader[T any] struct {
	filename  string
	validator func(T) error
}

// newLoader creates a new configuration loader
func newLoader[T any](filename string) *Loader[T] {
	return &Loader[T]{
		filename: filename,
	}
}

// applyOptions applies configuration options to the loader
func (l *Loader[T]) applyOptions(opts []Option[T]) {
	for _, opt := range opts {
		opt(l)
	}
}

// load loads and merges configuration from all sources
func (l *Loader[T]) load() (T, error) {
	var config T

	// Step 1: Apply defaults from struct tags
	if err := l.applyDefaults(&config); err != nil {
		return config, fmt.Errorf("failed to apply defaults: %w", err)
	}

	// Step 2: Load from YAML file (if it exists and is not empty)
	if l.filename != "" {
		if err := l.loadFromYAML(&config); err != nil {
			return config, fmt.Errorf("failed to load YAML: %w", err)
		}
	}

	// Step 3: Override with environment variables
	if err := l.loadFromEnv(&config); err != nil {
		return config, fmt.Errorf("failed to load environment variables: %w", err)
	}

	// Step 4: Run validation if provided
	if l.validator != nil {
		if err := l.validator(config); err != nil {
			return config, fmt.Errorf("validation failed: %w", err)
		}
	}

	return config, nil
}

// applyDefaults applies default values from struct tags
func (l *Loader[T]) applyDefaults(config *T) error {
	v := reflect.ValueOf(config).Elem()
	t := v.Type()

	if v.Kind() != reflect.Struct {
		return fmt.Errorf("config type must be a struct")
	}

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)

		// Get default tag value
		defaultVal := fieldType.Tag.Get("default")
		if defaultVal == "" {
			continue
		}

		// Set the default value
		if err := setField(field, defaultVal); err != nil {
			return fmt.Errorf("failed to set default for field %s: %w", fieldType.Name, err)
		}
	}

	return nil
}

// loadFromYAML loads configuration from a YAML file
func (l *Loader[T]) loadFromYAML(config *T) error {
	// Read file
	data, err := os.ReadFile(l.filename)
	if err != nil {
		// If file doesn't exist, that's okay (we'll use defaults)
		if os.IsNotExist(err) {
			return fmt.Errorf("file (%s) does not exist", l.filename)
		}
		return err
	}

	// If file is empty, skip parsing
	if len(data) == 0 {
		return nil
	}

	// Parse YAML
	if err := yaml.Unmarshal(data, config); err != nil {
		return err
	}

	return nil
}

// loadFromEnv loads configuration from environment variables
func (l *Loader[T]) loadFromEnv(config *T) error {
	v := reflect.ValueOf(config).Elem()
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)

		// Get env tag value
		envVar := fieldType.Tag.Get("env")
		if envVar == "" {
			continue
		}

		// Get environment variable value
		envVal := os.Getenv(envVar)
		if envVal == "" {
			continue
		}

		// Set the environment value
		if err := setField(field, envVal); err != nil {
			return fmt.Errorf("failed to set env var %s for field %s: %w", envVar, fieldType.Name, err)
		}
	}

	return nil
}

// setField sets a reflect.Value from a string value
func setField(field reflect.Value, value string) error {
	if !field.CanSet() {
		return fmt.Errorf("field cannot be set")
	}

	switch field.Kind() {
	case reflect.String:
		field.SetString(value)

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		// Handle time.Duration specially
		if field.Type() == reflect.TypeOf(time.Duration(0)) {
			d, err := time.ParseDuration(value)
			if err != nil {
				return err
			}
			field.SetInt(int64(d))
		} else {
			intVal, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return err
			}
			field.SetInt(intVal)
		}

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		uintVal, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return err
		}
		field.SetUint(uintVal)

	case reflect.Float32, reflect.Float64:
		floatVal, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return err
		}
		field.SetFloat(floatVal)

	case reflect.Bool:
		boolVal, err := strconv.ParseBool(value)
		if err != nil {
			return err
		}
		field.SetBool(boolVal)

	default:
		return fmt.Errorf("unsupported field type: %s", field.Kind())
	}

	return nil
}
