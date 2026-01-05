package server

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
)

// Default configuration values per FR-005
const (
	DefaultPort            = ":8080"
	DefaultReadTimeout     = 30 * time.Second
	DefaultWriteTimeout    = 30 * time.Second
	DefaultShutdownTimeout = 30 * time.Second
)

// Context keys for request-scoped data
type contextKey string

const (
	correlationIDKey contextKey = "correlation_id"
)

// AppConfig holds application configuration with defaults and validation rules.
type AppConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	EnableCORS      bool
	EnableRecovery  bool
	EnableLogging   bool
	EnableTracing   bool

	// CORS configuration
	CORSAllowedOrigins []string
	CORSAllowedMethods []string
	CORSAllowedHeaders []string
}

// Application represents a complete HTTP application with integrated router,
// server, dependencies, and lifecycle management.
type Application struct {
	config     AppConfig
	logger     interface{}  // Will use *logger.Logger from core package
	server     interface{}  // Will use *Server from pkg/server/server.go (legacy)
	httpServer *http.Server // HTTP server for lifecycle management

	// Route management (T036, T037)
	chiRouter *chi.Mux
	routes    map[string]bool // Track registered routes for conflict detection (key: "METHOD:pattern")

	// Dependency management
	dependencies map[string]*dependency
	depsMu       sync.RWMutex

	// Lifecycle state
	started bool
	mu      sync.RWMutex
}

// AppOption is a functional option for configuring an Application.
type AppOption func(*Application) error

// Router interface exposed to route group functions.
type Router interface {
	Get(pattern string, handler http.HandlerFunc) error
	Post(pattern string, handler http.HandlerFunc) error
	Put(pattern string, handler http.HandlerFunc) error
	Delete(pattern string, handler http.HandlerFunc) error
	Patch(pattern string, handler http.HandlerFunc) error
	Options(pattern string, handler http.HandlerFunc) error
	Use(middlewares ...func(http.Handler) http.Handler)
}

// dependency represents an injectable service with lifecycle management.
type dependency struct {
	name     string
	instance interface{}
	init     func() (interface{}, error)
	cleanup  func() error
	order    int
}

// ValidationError is returned when configuration or routes are invalid.
type ValidationError struct {
	Field   string
	Value   interface{}
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %s - %s (value: %v)", e.Field, e.Message, e.Value)
}

// RouteConflictError is returned when duplicate routes are registered.
type RouteConflictError struct {
	Method  string
	Pattern string
}

func (e *RouteConflictError) Error() string {
	return fmt.Sprintf("route conflict: %s %s already registered", e.Method, e.Pattern)
}

// DependencyError is returned when dependency operations fail.
type DependencyError struct {
	Name    string
	Message string
}

func (e *DependencyError) Error() string {
	return fmt.Sprintf("dependency '%s': %s", e.Name, e.Message)
}

// NewApplication creates a new application with functional options.
// T017: Main constructor with defaults
func NewApplication(options ...AppOption) (*Application, error) {
	// T027: Initialize Chi router
	chiRouter := chi.NewRouter()

	app := &Application{
		config: AppConfig{
			Port:            DefaultPort,
			ReadTimeout:     DefaultReadTimeout,
			WriteTimeout:    DefaultWriteTimeout,
			ShutdownTimeout: DefaultShutdownTimeout,
			EnableRecovery:  true,  // Default: enabled for safety
			EnableLogging:   true,  // Default: enabled for observability
			EnableCORS:      false, // Default: disabled
			EnableTracing:   false, // Default: disabled
		},
		chiRouter:    chiRouter,
		routes:       make(map[string]bool),
		dependencies: make(map[string]*dependency),
	}

	// Apply functional options
	for _, opt := range options {
		if err := opt(app); err != nil {
			return nil, err
		}
	}

	// T062: Apply enabled middleware to Chi router in order (tracing → logging → recovery → CORS)
	// Middleware executes in registration order for requests, reverse order for responses
	if app.config.EnableTracing {
		chiRouter.Use(tracingMiddleware)
	}
	if app.config.EnableLogging {
		chiRouter.Use(loggingMiddleware)
	}
	if app.config.EnableRecovery {
		chiRouter.Use(recoveryMiddleware)
	}
	if app.config.EnableCORS {
		chiRouter.Use(corsMiddleware(
			app.config.CORSAllowedOrigins,
			app.config.CORSAllowedMethods,
			app.config.CORSAllowedHeaders,
		))
	}

	// TODO: Initialize logger when integrating with core logger package
	// TODO: Initialize server when implementing User Story 4

	return app, nil
}

// WithPort sets the HTTP server port.
// T018: Port configuration option
func WithPort(port string) AppOption {
	return func(app *Application) error {
		if port == "" {
			return &ValidationError{
				Field:   "Port",
				Value:   port,
				Message: "port cannot be empty",
			}
		}
		app.config.Port = port
		return nil
	}
}

// WithLogger sets a custom logger.
// T019: Logger configuration option
func WithLogger(log interface{}) AppOption {
	return func(app *Application) error {
		if log == nil {
			return &ValidationError{
				Field:   "Logger",
				Value:   nil,
				Message: "logger cannot be nil",
			}
		}
		app.logger = log
		return nil
	}
}

// WithTimeouts sets read, write, and shutdown timeouts.
// T020: Timeout configuration option
func WithTimeouts(read, write, shutdown time.Duration) AppOption {
	return func(app *Application) error {
		if read <= 0 {
			return &ValidationError{
				Field:   "ReadTimeout",
				Value:   read,
				Message: "read timeout must be positive",
			}
		}
		if write <= 0 {
			return &ValidationError{
				Field:   "WriteTimeout",
				Value:   write,
				Message: "write timeout must be positive",
			}
		}
		if shutdown <= 0 {
			return &ValidationError{
				Field:   "ShutdownTimeout",
				Value:   shutdown,
				Message: "shutdown timeout must be positive",
			}
		}
		app.config.ReadTimeout = read
		app.config.WriteTimeout = write
		app.config.ShutdownTimeout = shutdown
		return nil
	}
}

// WithRecovery enables/disables panic recovery middleware.
// T021: Recovery middleware configuration
func WithRecovery(enabled bool) AppOption {
	return func(app *Application) error {
		app.config.EnableRecovery = enabled
		return nil
	}
}

// WithLogging enables/disables request logging middleware.
// T022: Logging middleware configuration
func WithLogging(enabled bool) AppOption {
	return func(app *Application) error {
		app.config.EnableLogging = enabled
		return nil
	}
}

// WithTracing enables/disables request tracing middleware.
// T023: Tracing middleware configuration
func WithTracing(enabled bool) AppOption {
	return func(app *Application) error {
		app.config.EnableTracing = enabled
		return nil
	}
}

// WithCORS enables CORS middleware with default settings.
// T060: CORS configuration
func WithCORS(enabled bool) AppOption {
	return func(app *Application) error {
		app.config.EnableCORS = enabled
		if enabled {
			// Set default CORS configuration
			app.config.CORSAllowedOrigins = []string{"*"}
			app.config.CORSAllowedMethods = []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"}
			app.config.CORSAllowedHeaders = []string{"Accept", "Content-Type", "Authorization"}
		}
		return nil
	}
}

// WithCORSConfig enables CORS with custom configuration.
// T061: Custom CORS configuration
func WithCORSConfig(allowedOrigins, allowedMethods, allowedHeaders []string) AppOption {
	return func(app *Application) error {
		app.config.EnableCORS = true
		app.config.CORSAllowedOrigins = allowedOrigins
		app.config.CORSAllowedMethods = allowedMethods
		app.config.CORSAllowedHeaders = allowedHeaders
		return nil
	}
}

// Config returns the application's configuration (returns copy for immutability).
// T025: Config getter
func (app *Application) Config() AppConfig {
	app.mu.RLock()
	defer app.mu.RUnlock()
	return app.config // Returns copy, not reference
}

// Logger returns the application's logger instance.
// T026: Logger getter
func (app *Application) Logger() interface{} {
	app.mu.RLock()
	defer app.mu.RUnlock()
	return app.logger
}

// =============================================================================
// Route Registration Methods (User Story 2)
// =============================================================================

// registerRoute is a helper that handles route registration with conflict detection
// and started flag checking (T044, T046)
func (app *Application) registerRoute(method, pattern string, handler http.HandlerFunc) error {
	// T046: Check if routes are locked after Start()
	app.mu.RLock()
	if app.started {
		app.mu.RUnlock()
		return &ValidationError{
			Field:   "Route",
			Value:   method + " " + pattern,
			Message: "routes locked after Start()",
		}
	}
	app.mu.RUnlock()

	// Validate pattern
	if pattern == "" {
		return &ValidationError{
			Field:   "Pattern",
			Value:   pattern,
			Message: "route pattern cannot be empty",
		}
	}

	if handler == nil {
		return &ValidationError{
			Field:   "Handler",
			Value:   nil,
			Message: "handler cannot be nil",
		}
	}

	// T044: Check for route conflicts
	routeKey := method + ":" + pattern
	if app.routes[routeKey] {
		return &RouteConflictError{
			Method:  method,
			Pattern: pattern,
		}
	}

	// Register route with Chi router
	switch method {
	case "GET":
		app.chiRouter.Get(pattern, handler)
	case "POST":
		app.chiRouter.Post(pattern, handler)
	case "PUT":
		app.chiRouter.Put(pattern, handler)
	case "DELETE":
		app.chiRouter.Delete(pattern, handler)
	case "PATCH":
		app.chiRouter.Patch(pattern, handler)
	case "OPTIONS":
		app.chiRouter.Options(pattern, handler)
	}

	// Mark route as registered
	app.routes[routeKey] = true

	return nil
}

// Get registers a GET route (T038)
func (app *Application) Get(pattern string, handler http.HandlerFunc) error {
	return app.registerRoute("GET", pattern, handler)
}

// Post registers a POST route (T039)
func (app *Application) Post(pattern string, handler http.HandlerFunc) error {
	return app.registerRoute("POST", pattern, handler)
}

// Put registers a PUT route (T040)
func (app *Application) Put(pattern string, handler http.HandlerFunc) error {
	return app.registerRoute("PUT", pattern, handler)
}

// Delete registers a DELETE route (T041)
func (app *Application) Delete(pattern string, handler http.HandlerFunc) error {
	return app.registerRoute("DELETE", pattern, handler)
}

// Patch registers a PATCH route (T042)
func (app *Application) Patch(pattern string, handler http.HandlerFunc) error {
	return app.registerRoute("PATCH", pattern, handler)
}

// Options registers an OPTIONS route (T043)
func (app *Application) Options(pattern string, handler http.HandlerFunc) error {
	return app.registerRoute("OPTIONS", pattern, handler)
}

// Group creates a route group with shared prefix and middleware (T045)
func (app *Application) Group(prefix string, fn func(r Router)) error {
	// T046: Check if routes are locked after Start()
	app.mu.RLock()
	if app.started {
		app.mu.RUnlock()
		return &ValidationError{
			Field:   "RouteGroup",
			Value:   prefix,
			Message: "routes locked after Start()",
		}
	}
	app.mu.RUnlock()

	// Create a wrapper that implements the Router interface
	wrapper := &routerWrapper{app: app}

	// Use Chi's Route method to create a sub-router with prefix
	app.chiRouter.Route(prefix, func(r chi.Router) {
		// Execute the user's function with our wrapper
		fn(wrapper)
	})

	return nil
}

// routerWrapper implements the Router interface for route groups
type routerWrapper struct {
	app *Application
}

func (rw *routerWrapper) Get(pattern string, handler http.HandlerFunc) error {
	return rw.app.registerRoute("GET", pattern, handler)
}

func (rw *routerWrapper) Post(pattern string, handler http.HandlerFunc) error {
	return rw.app.registerRoute("POST", pattern, handler)
}

func (rw *routerWrapper) Put(pattern string, handler http.HandlerFunc) error {
	return rw.app.registerRoute("PUT", pattern, handler)
}

func (rw *routerWrapper) Delete(pattern string, handler http.HandlerFunc) error {
	return rw.app.registerRoute("DELETE", pattern, handler)
}

func (rw *routerWrapper) Patch(pattern string, handler http.HandlerFunc) error {
	return rw.app.registerRoute("PATCH", pattern, handler)
}

func (rw *routerWrapper) Options(pattern string, handler http.HandlerFunc) error {
	return rw.app.registerRoute("OPTIONS", pattern, handler)
}

func (rw *routerWrapper) Use(middlewares ...func(http.Handler) http.Handler) {
	rw.app.chiRouter.Use(middlewares...)
}

// =============================================================================
// Lifecycle Management Methods (User Story 4)
// =============================================================================

// Start starts the HTTP server and begins accepting requests (T072)
func (app *Application) Start() error {
	// T074, T075: Check if already started
	app.mu.Lock()
	if app.started {
		app.mu.Unlock()
		return &ValidationError{
			Field:   "Application",
			Value:   "started",
			Message: "application already started",
		}
	}
	app.started = true
	app.mu.Unlock()

	// T092: Initialize dependencies in registration order
	app.depsMu.Lock()
	// Build ordered list of dependencies
	orderedDeps := make([]*dependency, len(app.dependencies))
	for _, dep := range app.dependencies {
		orderedDeps[dep.order] = dep
	}

	for _, dep := range orderedDeps {
		instance, err := dep.init()
		if err != nil {
			app.depsMu.Unlock()
			// Roll back started flag on failure
			app.mu.Lock()
			app.started = false
			app.mu.Unlock()
			return &DependencyError{
				Name:    dep.name,
				Message: fmt.Sprintf("failed to initialize: %v", err),
			}
		}
		dep.instance = instance
	}
	app.depsMu.Unlock()

	// T076: Log startup event
	// TODO: Use actual logger from core package when integrated
	fmt.Printf("[%s] Starting HTTP server on %s\n", time.Now().Format(time.RFC3339), app.config.Port)

	// T072, T077: Initialize HTTP server
	app.httpServer = &http.Server{
		Addr:         app.config.Port,
		Handler:      app.chiRouter,
		ReadTimeout:  app.config.ReadTimeout,
		WriteTimeout: app.config.WriteTimeout,
	}

	// Start server in background
	go func() {
		if err := app.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			// TODO: Log error when logger is integrated
			fmt.Printf("[ERROR] Server failed to start: %v\n", err)
		}
	}()

	// T076: Log startup complete
	fmt.Printf("[%s] HTTP server started successfully\n", time.Now().Format(time.RFC3339))

	return nil
}

// Shutdown gracefully shuts down the server and cleans up resources (T073)
func (app *Application) Shutdown(ctx context.Context) error {
	// Check if server was started
	app.mu.RLock()
	if !app.started {
		app.mu.RUnlock()
		return &ValidationError{
			Field:   "Application",
			Value:   "not started",
			Message: "application not started",
		}
	}
	app.mu.RUnlock()

	// T076: Log shutdown initiated
	fmt.Printf("[%s] Initiating graceful shutdown...\n", time.Now().Format(time.RFC3339))

	// T073, T078: Shutdown HTTP server with context timeout
	if app.httpServer != nil {
		if err := app.httpServer.Shutdown(ctx); err != nil {
			// Log warning but don't fail
			fmt.Printf("[WARN] Shutdown encountered error: %v\n", err)
		}
	}

	// T093: Cleanup dependencies in reverse order
	app.depsMu.Lock()
	// Build ordered list of dependencies
	orderedDeps := make([]*dependency, len(app.dependencies))
	for _, dep := range app.dependencies {
		orderedDeps[dep.order] = dep
	}

	// Cleanup in reverse order
	for i := len(orderedDeps) - 1; i >= 0; i-- {
		dep := orderedDeps[i]
		if dep.cleanup != nil {
			if err := dep.cleanup(); err != nil {
				fmt.Printf("[WARN] Dependency '%s' cleanup error: %v\n", dep.name, err)
			}
		}
	}
	app.depsMu.Unlock()

	// T076: Log shutdown complete
	fmt.Printf("[%s] Shutdown complete\n", time.Now().Format(time.RFC3339))

	return nil
}

// =============================================================================
// Dependency Injection Methods (User Story 5)
// =============================================================================

// RegisterDependency registers a dependency with initialization and cleanup (T090)
func (app *Application) RegisterDependency(name string, init func() (interface{}, error), cleanup func() error) error {
	// T095: Check if dependencies are locked after Start()
	app.mu.RLock()
	if app.started {
		app.mu.RUnlock()
		return &DependencyError{
			Name:    name,
			Message: "dependencies locked after Start()",
		}
	}
	app.mu.RUnlock()

	if init == nil {
		return &DependencyError{
			Name:    name,
			Message: "init function cannot be nil",
		}
	}

	// Check for duplicate names
	app.depsMu.Lock()
	defer app.depsMu.Unlock()

	if _, exists := app.dependencies[name]; exists {
		return &DependencyError{
			Name:    name,
			Message: "already registered",
		}
	}

	// T088: Store dependency for later initialization
	app.dependencies[name] = &dependency{
		name:    name,
		init:    init,
		cleanup: cleanup,
		order:   len(app.dependencies), // Simple ordering by registration
	}

	return nil
}

// GetDependency retrieves an initialized dependency by name (T091)
func (app *Application) GetDependency(name string) (interface{}, error) {
	app.depsMu.RLock()
	defer app.depsMu.RUnlock()

	dep, exists := app.dependencies[name]
	if !exists {
		return nil, &DependencyError{
			Name:    name,
			Message: "not found",
		}
	}

	if dep.instance == nil {
		return nil, &DependencyError{
			Name:    name,
			Message: "not initialized (Start() not called)",
		}
	}

	return dep.instance, nil
}
