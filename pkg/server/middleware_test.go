package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// =============================================================================
// User Story 3: Middleware Integration Tests
// =============================================================================

// T049: Test for logging middleware
func TestLoggingMiddleware(t *testing.T) {
	app, err := NewApplication(WithLogging(true))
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

	// Create test request
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	// Execute request through router
	app.chiRouter.ServeHTTP(w, req)

	// Verify response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

// T050: Test for recovery middleware (panic handling)
func TestRecoveryMiddleware(t *testing.T) {
	app, err := NewApplication(WithRecovery(true))
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	panicHandler := func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	}

	err = app.Get("/panic", panicHandler)
	if err != nil {
		t.Fatalf("Get() failed: %v", err)
	}

	// Create test request
	req := httptest.NewRequest("GET", "/panic", nil)
	w := httptest.NewRecorder()

	// Execute request - should recover from panic
	app.chiRouter.ServeHTTP(w, req)

	// Verify recovery happened (should return 500, not panic)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500 after panic recovery, got %d", w.Code)
	}
}

// T051: Test for CORS middleware with preflight OPTIONS
func TestCORSMiddleware(t *testing.T) {
	app, err := NewApplication(
		WithCORSConfig(
			[]string{"https://example.com"},
			[]string{"GET", "POST"},
			[]string{"Content-Type"},
		),
	)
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

	// Create preflight OPTIONS request
	req := httptest.NewRequest("OPTIONS", "/test", nil)
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("Access-Control-Request-Method", "GET")
	w := httptest.NewRecorder()

	// Execute request
	app.chiRouter.ServeHTTP(w, req)

	// Verify CORS headers are set
	if w.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Error("Expected Access-Control-Allow-Origin header to be set")
	}
}

// T052: Test for WithCORS option
func TestWithCORS(t *testing.T) {
	app, err := NewApplication(WithCORS(true))
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	if !app.config.EnableCORS {
		t.Error("Expected EnableCORS to be true")
	}
}

// T053: Test for WithCORSConfig option
func TestWithCORSConfig(t *testing.T) {
	origins := []string{"https://example.com"}
	methods := []string{"GET", "POST"}
	headers := []string{"Content-Type"}

	app, err := NewApplication(WithCORSConfig(origins, methods, headers))
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	if !app.config.EnableCORS {
		t.Error("Expected EnableCORS to be true with WithCORSConfig")
	}
}

// T054: Test for request tracing middleware (correlation ID)
func TestTracingMiddleware(t *testing.T) {
	app, err := NewApplication(WithTracing(true))
	if err != nil {
		t.Fatalf("NewApplication() failed: %v", err)
	}

	var correlationID string
	handler := func(w http.ResponseWriter, r *http.Request) {
		// Extract correlation ID from context
		if id := r.Context().Value(correlationIDKey); id != nil {
			correlationID = id.(string)
		}
		w.WriteHeader(http.StatusOK)
	}

	err = app.Get("/test", handler)
	if err != nil {
		t.Fatalf("Get() failed: %v", err)
	}

	// Create test request
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	// Execute request
	app.chiRouter.ServeHTTP(w, req)

	// Verify correlation ID was set
	if correlationID == "" {
		t.Error("Expected correlation ID to be set in context")
	}

	// Verify correlation ID is in response headers
	if w.Header().Get("X-Correlation-ID") == "" {
		t.Error("Expected X-Correlation-ID header to be set")
	}
}

// T055: Test for middleware execution order
func TestMiddlewareExecutionOrder(t *testing.T) {
	app, err := NewApplication(
		WithTracing(true),
		WithLogging(true),
		WithRecovery(true),
	)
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

	// Create test request
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	// Execute request - all middleware should execute in order
	app.chiRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}
