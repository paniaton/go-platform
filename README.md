# Go Platform - Core Library Packages

A collection of idiomatic, minimalistic Go library packages for building production-ready services. Built with Go 1.24+ and prioritizing standard library usage.

## Packages

- **config**: Multi-source configuration loading (YAML, environment variables, defaults) with validation
- **logger**: Structured JSON logging with correlation IDs and log level filtering
- **errors**: Error wrapping with context and metadata, supporting error chains
- **httputils**: HTTP utilities including RFC 7807 error responses, middleware composition, and request parsing
- **server**: Production-ready HTTP server with graceful shutdown, health checks, and Prometheus metrics

## Features

- 🔧 **Minimal Dependencies**: Only gopkg.in/yaml.v3 for YAML parsing; everything else uses Go standard library
- 🎯 **Type-Safe**: Generic configuration loading, strong typing throughout
- 🧪 **Test-Driven**: Developed with TDD practices, >80% test coverage
- 📊 **Observable**: Structured logging, Prometheus metrics, correlation IDs
- 🔒 **Production-Ready**: Graceful shutdown, panic recovery, TLS support
- ⚡ **Performance**: Benchmarked and optimized for high-throughput services

## Quick Start

```go
package main

import (
    "context"
    "net/http"
    "time"

    "github.com/yourorg/go-platform/pkg/config"
    "github.com/yourorg/go-platform/pkg/logger"
    "github.com/yourorg/go-platform/pkg/server"
)

type AppConfig struct {
    Server  ServerConfig  `yaml:"server"`
    Logging LoggerConfig  `yaml:"logging"`
}

type ServerConfig struct {
    Port int `yaml:"port" env:"PORT" default:"8080"`
}

type LoggerConfig struct {
    Level string `yaml:"level" env:"LOG_LEVEL" default:"info"`
}

func main() {
    // Load configuration
    cfg, err := config.Load[AppConfig]("config.yaml")
    if err != nil {
        panic(err)
    }

    // Create logger
    log := logger.New(logger.Config{
        Level:  logger.LevelInfo,
        Output: os.Stdout,
    })

    // Create and start server
    srv := server.New(server.Config{
        Port: cfg.Server.Port,
        ReadTimeout:  30 * time.Second,
        WriteTimeout: 30 * time.Second,
    }, log)

    srv.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Hello, World!"))
    })

    srv.EnableHealthCheck("/health")
    srv.EnableMetrics("/metrics")

    go srv.Start()
    <-srv.WaitForShutdown()
}
```

## Installation

```bash
go get github.com/yourorg/go-platform@latest
```

## Documentation

See the [docs/](./docs/) directory for detailed package guides:

- [Architecture](./docs/architecture.md)
- [Config Package](./docs/config.md)
- [Logger Package](./docs/logger.md)
- [Errors Package](./docs/errors.md)
- [HTTP Utils Package](./docs/httputils.md)
- [Server Package](./docs/server.md)

## Examples

Check the [examples/](./examples/) directory for complete working examples.

## Requirements

- Go 1.24 or higher
- gopkg.in/yaml.v3 (automatically installed)

## Performance Targets

- Configuration loading: <100ms for 1000 settings
- Logging throughput: 10,000 msgs/sec
- HTTP server: 1,000 req/s with p95 <10ms
- Error wrapping overhead: <1μs per operation

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run benchmarks
go test -bench=. ./...

# Run linters
golangci-lint run
```

## License

See [LICENSE](./LICENSE) file for details.

## Contributing

This library follows strict TDD practices and constitutional principles. See the project constitution in `.specify/memory/constitution.md` for development guidelines.
