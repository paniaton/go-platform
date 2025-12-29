# Config Package

Package config provides configuration loading from multiple sources with validation and type safety.

The config package enables loading application configuration from YAML files, environment variables, and struct tag defaults with automatic precedence handling. It uses Go generics for type-safe configuration loading.

## Basic Usage

```go
type AppConfig struct {
    Port    int           `yaml:"port" env:"PORT" default:"8080"`
    Host    string        `yaml:"host" env:"HOST" default:"localhost"`
    Timeout time.Duration `yaml:"timeout" env:"TIMEOUT" default:"30s"`
}

cfg, err := config.Load[AppConfig]("config.yaml")
if err != nil {
    log.Fatal(err)
}
```

## Configuration Precedence

Values are merged with the following precedence (highest to lowest):

1. Environment variables (from `env:"VAR_NAME"` tags)
2. YAML file values
3. Default values (from `default:"value"` tags)

## Validation

Custom validation can be added using the [WithValidator] option:

```go
validator := func(cfg AppConfig) error {
    if cfg.Port < 1 || cfg.Port > 65535 {
        return errors.New("port must be between 1 and 65535")
    }
    return nil
}

cfg, err := config.Load("config.yaml", config.WithValidator(validator))
```

## Supported Types

The following types are supported in configuration structs:

- `string`
- `int`, `int8`, `int16`, `int32`, `int64`
- `uint`, `uint8`, `uint16`, `uint32`, `uint64`
- `float32`, `float64`
- `bool`
- [time.Duration]
- Slices of any of the above types

## Thread Safety

Once loaded, configuration values are immutable and safe for concurrent access.
