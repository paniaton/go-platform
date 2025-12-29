package server

import (
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/yourorg/go-platform/pkg/logger"
)

// T089: Contract test for server creation
func TestNew_Contract(t *testing.T) {
	log := logger.New(logger.Config{
		Level: logger.LevelInfo,
	})

	srv := New(Config{
		Port: 8080,
	}, log)

	assert.NotNil(t, srv)
}

// T090: Server lifecycle tests
func TestServer_StartAndStop(t *testing.T) {
	log := logger.New(logger.Config{
		Level: logger.LevelInfo,
	})

	srv := New(Config{
		Port:         8081,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}, log)

	// Add a simple handler
	srv.Handle("GET /test", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))

	// Start server in background
	errChan := make(chan error, 1)
	go func() {
		errChan <- srv.Start()
	}()

	// Wait for server to start
	time.Sleep(100 * time.Millisecond)

	// Test that server is responding
	resp, err := http.Get("http://localhost:8081/test")
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	resp.Body.Close()

	// Stop server
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = srv.Shutdown(ctx)
	assert.NoError(t, err)

	// Verify Start() returned (with ErrServerClosed on graceful shutdown)
	select {
	case err := <-errChan:
		if err != nil && err != http.ErrServerClosed {
			t.Fatalf("unexpected error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("server did not shut down in time")
	}
}

// T091: Route registration tests
func TestServer_RouteRegistration(t *testing.T) {
	log := logger.New(logger.Config{
		Level: logger.LevelInfo,
	})

	srv := New(Config{
		Port: 8082,
	}, log)

	// Register multiple routes
	srv.Handle("GET /users", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("users"))
	}))

	srv.Handle("POST /users", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))

	srv.Handle("GET /users/{id}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		w.Write([]byte(id))
	}))

	// Start server
	go srv.Start()
	time.Sleep(100 * time.Millisecond)
	defer srv.Shutdown(context.Background())

	// Test GET /users
	resp, _ := http.Get("http://localhost:8082/users")
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	assert.Equal(t, "users", string(body))

	// Test POST /users
	resp, _ = http.Post("http://localhost:8082/users", "application/json", nil)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	resp.Body.Close()

	// Test path parameters
	resp, _ = http.Get("http://localhost:8082/users/123")
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	assert.Equal(t, "123", string(body))
}

// T092: Handler integration tests
func TestServer_WithMiddleware(t *testing.T) {
	log := logger.New(logger.Config{
		Level: logger.LevelInfo,
	})

	srv := New(Config{
		Port:           8083,
		EnableCORS:     true,
		EnableRecovery: true,
	}, log)

	srv.Handle("GET /test", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}))

	go srv.Start()
	time.Sleep(100 * time.Millisecond)
	defer srv.Shutdown(context.Background())

	// Test CORS headers
	req, _ := http.NewRequest("GET", "http://localhost:8083/test", nil)
	req.Header.Set("Origin", "https://example.com")
	resp, _ := http.DefaultClient.Do(req)
	defer resp.Body.Close()

	assert.Equal(t, "*", resp.Header.Get("Access-Control-Allow-Origin"))
}

// T093: Health check tests
func TestServer_HealthCheck(t *testing.T) {
	log := logger.New(logger.Config{
		Level: logger.LevelInfo,
	})

	srv := New(Config{
		Port: 8084,
	}, log)

	go srv.Start()
	time.Sleep(100 * time.Millisecond)
	defer srv.Shutdown(context.Background())

	// Default health check endpoint
	resp, err := http.Get("http://localhost:8084/health")
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	assert.Contains(t, string(body), "status")
}

// T094: Server configuration tests
func TestServer_Configuration(t *testing.T) {
	tests := []struct {
		name   string
		config Config
	}{
		{
			name: "default configuration",
			config: Config{
				Port: 8085,
			},
		},
		{
			name: "with timeouts",
			config: Config{
				Port:         8086,
				ReadTimeout:  10 * time.Second,
				WriteTimeout: 10 * time.Second,
				IdleTimeout:  30 * time.Second,
			},
		},
		{
			name: "with TLS",
			config: Config{
				Port:     8087,
				CertFile: "cert.pem",
				KeyFile:  "key.pem",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := logger.New(logger.Config{
				Level: logger.LevelInfo,
			})

			srv := New(tt.config, log)
			assert.NotNil(t, srv)
		})
	}
}

// Test graceful shutdown
func TestServer_GracefulShutdown(t *testing.T) {
	log := logger.New(logger.Config{
		Level: logger.LevelInfo,
	})

	srv := New(Config{
		Port: 8088,
	}, log)

	// Add handler that takes time
	srv.Handle("GET /slow", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.Write([]byte("done"))
	}))

	go srv.Start()
	time.Sleep(100 * time.Millisecond)

	// Start a slow request
	responseChan := make(chan *http.Response, 1)
	go func() {
		resp, _ := http.Get("http://localhost:8088/slow")
		responseChan <- resp
	}()

	time.Sleep(50 * time.Millisecond)

	// Shutdown should wait for request to complete
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := srv.Shutdown(ctx)
	assert.NoError(t, err)

	// Request should complete
	resp := <-responseChan
	assert.NotNil(t, resp)
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	assert.Equal(t, "done", string(body))
}

// Test server with custom handler
func TestServer_CustomHandler(t *testing.T) {
	log := logger.New(logger.Config{
		Level: logger.LevelInfo,
	})

	srv := New(Config{
		Port: 8089,
	}, log)

	// Create a custom mux
	mux := http.NewServeMux()
	mux.HandleFunc("GET /custom", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("custom"))
	})

	srv.SetHandler(mux)

	go srv.Start()
	time.Sleep(100 * time.Millisecond)
	defer srv.Shutdown(context.Background())

	resp, _ := http.Get("http://localhost:8089/custom")
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	assert.Equal(t, "custom", string(body))
}

// Benchmark server throughput
func BenchmarkServer_HandleRequest(b *testing.B) {
	log := logger.New(logger.Config{
		Level: logger.LevelInfo,
	})

	srv := New(Config{
		Port: 8090,
	}, log)

	srv.Handle("GET /bench", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}))

	go srv.Start()
	time.Sleep(100 * time.Millisecond)
	defer srv.Shutdown(context.Background())

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			resp, err := client.Get("http://localhost:8090/bench")
			if err != nil {
				b.Fatal(err)
			}
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	})
}
