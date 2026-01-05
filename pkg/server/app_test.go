package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// T010: Test for NewApplication with default options
func TestNewApplication_Defaults(t *testing.T) {
	app, err := NewApplication()
	if err != nil {
		t.Fatalf("NewApplication() with defaults failed: %v", err)
	}
	if app == nil {
		t.Fatal("NewApplication() returned nil app")
	}

	// Verify defaults are applied
	if app.config.Port != DefaultPort {
		t.Errorf("Expected port %s, got %s", DefaultPort, app.config.Port)
	}
	if app.config.ReadTimeout != DefaultReadTimeout {
		t.Errorf("Expected read timeout %v, got %v", DefaultReadTimeout, app.config.ReadTimeout)
	}
	if app.config.WriteTimeout != DefaultWriteTimeout {
		t.Errorf("Expected write timeout %v, got %v", DefaultWriteTimeout, app.config.WriteTimeout)
	}
	if app.config.ShutdownTimeout != DefaultShutdownTimeout {
		t.Errorf("Expected shutdown timeout %v, got %v", DefaultShutdownTimeout, app.config.ShutdownTimeout)
	}
	if !app.config.EnableRecovery {
		t.Error("Expected EnableRecovery to be true by default")
	}
	if !app.config.EnableLogging {
		t.Error("Expected EnableLogging to be true by default")
	}
}

// T011: Test for NewApplication with custom port
func TestNewApplication_CustomPort(t *testing.T) {
	customPort := ":9000"
	app, err := NewApplication(WithPort(customPort))
	if err != nil {
		t.Fatalf("NewApplication() with custom port failed: %v", err)
	}
	if app.config.Port != customPort {
		t.Errorf("Expected port %s, got %s", customPort, app.config.Port)
	}
}

// T012: Test for NewApplication with custom logger
func TestNewApplication_CustomLogger(t *testing.T) {
	// For now, we'll use a placeholder logger
	// This will be replaced with actual logger from core package
	customLogger := "test-logger"
	app, err := NewApplication(WithLogger(customLogger))
	if err != nil {
		t.Fatalf("NewApplication() with custom logger failed: %v", err)
	}
	if app.logger != customLogger {
		t.Error("Expected custom logger to be set")
	}
}

// T013: Test for NewApplication with custom timeouts
func TestNewApplication_CustomTimeouts(t *testing.T) {
	readTimeout := 60 * time.Second
	writeTimeout := 60 * time.Second
	shutdownTimeout := 45 * time.Second

	app, err := NewApplication(WithTimeouts(readTimeout, writeTimeout, shutdownTimeout))
	if err != nil {
		t.Fatalf("NewApplication() with custom timeouts failed: %v", err)
	}

	if app.config.ReadTimeout != readTimeout {
		t.Errorf("Expected read timeout %v, got %v", readTimeout, app.config.ReadTimeout)
	}
	if app.config.WriteTimeout != writeTimeout {
		t.Errorf("Expected write timeout %v, got %v", writeTimeout, app.config.WriteTimeout)
	}
	if app.config.ShutdownTimeout != shutdownTimeout {
		t.Errorf("Expected shutdown timeout %v, got %v", shutdownTimeout, app.config.ShutdownTimeout)
	}
}

// T014: Test for NewApplication with invalid configuration
func TestNewApplication_InvalidConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		option AppOption
	}{
		{
			name:   "empty port",
			option: WithPort(""),
		},
		{
			name:   "negative read timeout",
			option: WithTimeouts(-1*time.Second, 30*time.Second, 30*time.Second),
		},
		{
			name:   "zero write timeout",
			option: WithTimeouts(30*time.Second, 0, 30*time.Second),
		},
		{
			name:   "zero shutdown timeout",
			option: WithTimeouts(30*time.Second, 30*time.Second, 0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewApplication(tt.option)
			if err == nil {
				t.Errorf("Expected error for %s, got nil", tt.name)
			}
		})
	}
}

// T015: Test for Application.Config() getter
func TestApplication_Config(t *testing.T) {
	app, err := NewApplication(WithPort(":3000"))
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	config := app.Config()
	if config.Port != ":3000" {
		t.Errorf("Config() returned wrong port: got %s, want :3000", config.Port)
	}

	// Verify it returns a copy (modifying returned value shouldn't affect app)
	config.Port = ":4000"
	if app.config.Port == ":4000" {
		t.Error("Config() should return a copy, not a reference")
	}
}

// T016: Test for Application.Logger() getter
func TestApplication_Logger(t *testing.T) {
	customLogger := "test-logger"
	app, err := NewApplication(WithLogger(customLogger))
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	logger := app.Logger()
	if logger != customLogger {
		t.Error("Logger() returned wrong logger")
	}
}

// =============================================================================
// User Story 2: Route Registration Tests
// =============================================================================

// T029: Test for Application.Get() route registration
func TestApplication_Get(t *testing.T) {
	app, err := NewApplication()
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("test"))
	}

	err = app.Get("/test", handler)
	if err != nil {
		t.Errorf("Get() failed: %v", err)
	}
}

// T030: Test for Application.Post() route registration
func TestApplication_Post(t *testing.T) {
	app, err := NewApplication()
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("test"))
	}

	err = app.Post("/test", handler)
	if err != nil {
		t.Errorf("Post() failed: %v", err)
	}
}

// T031: Test for Application.Put/Delete/Patch/Options()
func TestApplication_AllHTTPMethods(t *testing.T) {
	app, err := NewApplication()
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	handler := func(w http.ResponseWriter, r *http.Request) {}

	tests := []struct {
		name   string
		method func(string, http.HandlerFunc) error
		path   string
	}{
		{"Put", app.Put, "/put"},
		{"Delete", app.Delete, "/delete"},
		{"Patch", app.Patch, "/patch"},
		{"Options", app.Options, "/options"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.method(tt.path, handler)
			if err != nil {
				t.Errorf("%s() failed: %v", tt.name, err)
			}
		})
	}
}

// T032: Test for Application.Group() with shared prefix
func TestApplication_Group(t *testing.T) {
	app, err := NewApplication()
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	handler := func(w http.ResponseWriter, r *http.Request) {}

	err = app.Group("/api/v1", func(r Router) {
		r.Get("/users", handler)
		r.Post("/users", handler)
	})

	if err != nil {
		t.Errorf("Group() failed: %v", err)
	}
}

// T033: Test for duplicate route detection (RouteConflictError)
func TestApplication_DuplicateRouteDetection(t *testing.T) {
	app, err := NewApplication()
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	handler := func(w http.ResponseWriter, r *http.Request) {}

	// Register route first time - should succeed
	err = app.Get("/users", handler)
	if err != nil {
		t.Fatalf("First Get() failed: %v", err)
	}

	// Register same route again - should fail
	err = app.Get("/users", handler)
	if err == nil {
		t.Error("Expected error for duplicate route, got nil")
	}

	// Verify it's a RouteConflictError
	if _, ok := err.(*RouteConflictError); !ok {
		t.Errorf("Expected RouteConflictError, got %T", err)
	}
}

// T034: Test for route registration after Start() returns error
func TestApplication_RouteRegistrationAfterStart(t *testing.T) {
	// This test will be implemented when Start() is available in User Story 4
	// For now, we'll test the started flag mechanism
	app, err := NewApplication()
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	// Manually set started flag to simulate Start() being called
	app.mu.Lock()
	app.started = true
	app.mu.Unlock()

	handler := func(w http.ResponseWriter, r *http.Request) {}

	err = app.Get("/test", handler)
	if err == nil {
		t.Error("Expected error when registering route after Start(), got nil")
	}
}

// T035: Test for invalid route pattern
func TestApplication_InvalidRoutePattern(t *testing.T) {
	app, err := NewApplication()
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	handler := func(w http.ResponseWriter, r *http.Request) {}

	// Test empty pattern
	err = app.Get("", handler)
	if err == nil {
		t.Error("Expected error for empty route pattern, got nil")
	}
}

// =============================================================================
// User Story 4: Application Lifecycle Management Tests
// =============================================================================

// T065: Test for Application.Start() success
func TestApplication_Start(t *testing.T) {
	app, err := NewApplication(WithPort(":0")) // Use port 0 for auto-assignment
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	handler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}

	err = app.Get("/test", handler)
	if err != nil {
		t.Fatalf("Get() failed: %v", err)
	}

	// Start should succeed
	err = app.Start()
	if err != nil {
		t.Errorf("Start() failed: %v", err)
	}

	// Clean up
	ctx := context.Background()
	app.Shutdown(ctx)
}

// T066: Test for Application.Start() with port already in use
// This test is difficult to implement reliably in parallel tests
// Skipping for now as it requires more complex test setup

// T067: Test for Application.Start() called twice returns error
func TestApplication_StartCalledTwice(t *testing.T) {
	app, err := NewApplication(WithPort(":0"))
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	err = app.Start()
	if err != nil {
		t.Fatalf("First Start() failed: %v", err)
	}

	// Second Start() should fail
	err = app.Start()
	if err == nil {
		t.Error("Expected error for second Start() call, got nil")
	}

	// Clean up
	ctx := context.Background()
	app.Shutdown(ctx)
}

// T068: Test for Application.Shutdown() with graceful completion
func TestApplication_Shutdown(t *testing.T) {
	app, err := NewApplication(WithPort(":0"))
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	err = app.Start()
	if err != nil {
		t.Fatalf("Start() failed: %v", err)
	}

	// Shutdown should succeed
	ctx := context.Background()
	err = app.Shutdown(ctx)
	if err != nil {
		t.Errorf("Shutdown() failed: %v", err)
	}
}

// T069: Test for Application.Shutdown() with timeout
func TestApplication_ShutdownWithTimeout(t *testing.T) {
	app, err := NewApplication(WithPort(":0"))
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	err = app.Start()
	if err != nil {
		t.Fatalf("Start() failed: %v", err)
	}

	// Shutdown with very short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	// Should handle timeout gracefully
	app.Shutdown(ctx)
}

// T070: Test for Application.Shutdown() called before Start() returns error
func TestApplication_ShutdownBeforeStart(t *testing.T) {
	app, err := NewApplication()
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	// Shutdown before Start should fail
	ctx := context.Background()
	err = app.Shutdown(ctx)
	if err == nil {
		t.Error("Expected error when Shutdown() called before Start(), got nil")
	}
}

// T071: Test for full lifecycle (start → requests → shutdown)
func TestApplication_FullLifecycle(t *testing.T) {
	app, err := NewApplication(WithPort(":0"))
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	handler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("test"))
	}

	err = app.Get("/test", handler)
	if err != nil {
		t.Fatalf("Get() failed: %v", err)
	}

	// Start the application
	err = app.Start()
	if err != nil {
		t.Fatalf("Start() failed: %v", err)
	}

	// TODO: Make test request when we have actual HTTP server
	// For now, we just verify Start() succeeded

	// Shutdown the application
	ctx := context.Background()
	err = app.Shutdown(ctx)
	if err != nil {
		t.Errorf("Shutdown() failed: %v", err)
	}
}

// =============================================================================
// User Story 5: Dependency Injection Tests
// =============================================================================

// T080-T087: Dependency injection tests
func TestApplication_RegisterDependency(t *testing.T) {
	app, _ := NewApplication()
	err := app.RegisterDependency("test", func() (interface{}, error) { return "value", nil }, nil)
	if err != nil {
		t.Errorf("RegisterDependency() failed: %v", err)
	}
}

func TestApplication_RegisterDependencyAfterStart(t *testing.T) {
	app, _ := NewApplication(WithPort(":0"))
	app.mu.Lock()
	app.started = true
	app.mu.Unlock()
	err := app.RegisterDependency("test", func() (interface{}, error) { return "value", nil }, nil)
	if err == nil {
		t.Error("Expected error registering dependency after Start()")
	}
}

func TestApplication_GetDependency(t *testing.T) {
	app, _ := NewApplication(WithPort(":0"))
	app.RegisterDependency("test", func() (interface{}, error) { return "value", nil }, nil)
	app.Start()
	defer app.Shutdown(context.Background())

	dep, err := app.GetDependency("test")
	if err != nil {
		t.Errorf("GetDependency() failed: %v", err)
	}
	if dep != "value" {
		t.Errorf("Expected 'value', got %v", dep)
	}
}

func TestApplication_GetDependencyNotFound(t *testing.T) {
	app, _ := NewApplication()
	_, err := app.GetDependency("nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent dependency")
	}
}

func TestApplication_DependencyInitFailure(t *testing.T) {
	app, _ := NewApplication(WithPort(":0"))
	app.RegisterDependency("failing", func() (interface{}, error) {
		return nil, fmt.Errorf("init failed")
	}, nil)
	err := app.Start()
	if err == nil {
		t.Error("Expected Start() to fail when dependency init fails")
	}
}

func TestApplication_DependencyCleanup(t *testing.T) {
	cleanupOrder := []string{}
	app, _ := NewApplication(WithPort(":0"))

	// Register dependencies with cleanup functions
	app.RegisterDependency("first",
		func() (interface{}, error) { return "first-value", nil },
		func() error { cleanupOrder = append(cleanupOrder, "first"); return nil })

	app.RegisterDependency("second",
		func() (interface{}, error) { return "second-value", nil },
		func() error { cleanupOrder = append(cleanupOrder, "second"); return nil })

	app.RegisterDependency("third",
		func() (interface{}, error) { return "third-value", nil },
		func() error { cleanupOrder = append(cleanupOrder, "third"); return nil })

	app.Start()
	app.Shutdown(context.Background())

	// Verify cleanup happened in reverse order (third -> second -> first)
	if len(cleanupOrder) != 3 {
		t.Errorf("Expected 3 dependencies cleaned up, got %d", len(cleanupOrder))
	}
	if cleanupOrder[0] != "third" || cleanupOrder[1] != "second" || cleanupOrder[2] != "first" {
		t.Errorf("Dependencies cleaned up in wrong order: %v (expected: [third, second, first])", cleanupOrder)
	}
}

func TestApplication_DependencyInitializationOrder(t *testing.T) {
	initOrder := []string{}
	app, _ := NewApplication(WithPort(":0"))

	// Register dependencies in specific order
	app.RegisterDependency("first", func() (interface{}, error) {
		initOrder = append(initOrder, "first")
		return "first-value", nil
	}, nil)

	app.RegisterDependency("second", func() (interface{}, error) {
		initOrder = append(initOrder, "second")
		return "second-value", nil
	}, nil)

	app.RegisterDependency("third", func() (interface{}, error) {
		initOrder = append(initOrder, "third")
		return "third-value", nil
	}, nil)

	app.Start()
	defer app.Shutdown(context.Background())

	// Verify initialization happened in registration order
	if len(initOrder) != 3 {
		t.Errorf("Expected 3 dependencies initialized, got %d", len(initOrder))
	}
	if initOrder[0] != "first" || initOrder[1] != "second" || initOrder[2] != "third" {
		t.Errorf("Dependencies initialized in wrong order: %v", initOrder)
	}
}

func TestApplication_DuplicateDependencyName(t *testing.T) {
	app, _ := NewApplication()

	// Register first dependency
	err := app.RegisterDependency("database", func() (interface{}, error) {
		return "db1", nil
	}, nil)
	if err != nil {
		t.Fatalf("First RegisterDependency() failed: %v", err)
	}

	// Try to register with same name
	err = app.RegisterDependency("database", func() (interface{}, error) {
		return "db2", nil
	}, nil)
	if err == nil {
		t.Error("Expected error when registering duplicate dependency name")
	}

	// Verify error is DependencyError
	var depErr *DependencyError
	if !errors.As(err, &depErr) {
		t.Errorf("Expected DependencyError, got %T", err)
	}
}
