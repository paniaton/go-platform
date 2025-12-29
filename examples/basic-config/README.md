# Basic Config Example

This example demonstrates the core features of the `config` package.

## Features Demonstrated

1. **Default Values**: Loading configuration with struct tag defaults
2. **YAML File Loading**: Reading configuration from `config.yaml`
3. **Environment Variable Override**: Using `env` tags to override configuration
4. **Validation**: Custom validation with clear error messages
5. **Multi-Source Precedence**: Environment > YAML > Defaults

## Running the Example

### Basic Usage

```bash
# Run with defaults
go run main.go

# Run with YAML configuration
go run main.go  # Will use config.yaml if present
```

### Environment Variable Override

```bash
# Override server port via environment variable
SERVER_PORT=9090 go run main.go

# Override multiple values
SERVER_PORT=8443 \
DB_HOST=production-db.example.com \
DB_PASSWORD=secret \
ENABLE_DEBUG=true \
go run main.go
```

### Expected Output

```
Basic Config Example
====================

Example 1: Load with defaults (no config file)

Defaults Only:
  Server:
    Host:         localhost
    Port:         8080
    ReadTimeout:  30s
    WriteTimeout: 30s
  Database:
    Host:         localhost
    Port:         5432
    Name:         myapp
    User:         postgres
    Password:     (not set)
  Features:
    Debug:        false
    Metrics:      true

Example 2: Load from config.yaml

From YAML:
  Server:
    Host:         0.0.0.0
    Port:         9090
    ReadTimeout:  60s
    WriteTimeout: 60s
  ...

✓ All examples completed successfully!
```

## Configuration Precedence

The example shows how values are loaded with precedence:

1. **Environment Variables** (highest priority)
   - `SERVER_PORT` overrides YAML `server.port`
   - `DB_PASSWORD` (should always be from env, never in YAML)

2. **YAML File** (middle priority)
   - `config.yaml` values override struct defaults
   - Used for deployment-specific configuration

3. **Struct Defaults** (lowest priority)
   - Defined in `default:"value"` tags
   - Provide sensible defaults for development

## Files

- `main.go` - Example application code
- `config.yaml` - Sample YAML configuration file
- `README.md` - This file

## Key Takeaways

- Use struct tags to define defaults, env vars, and YAML field names
- Environment variables are the recommended way to handle secrets
- Validation can enforce business rules after configuration is loaded
- Configuration is type-safe and immutable after loading
