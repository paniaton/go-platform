package main

// import (
// 	"context"
// 	"encoding/json"
// 	"fmt"
// 	"net/http"
// 	"os"
// 	"os/signal"
// 	"sync"
// 	"syscall"
// 	"time"

// 	"github.com/yourorg/go-platform/pkg/server"
// )

// // Advanced example demonstrating all Chi App Builder features
// // This example shows all User Stories (1-5):
// // - US1: Application Initialization with custom configuration
// // - US2: Route Registration with groups
// // - US3: Middleware Integration (logging, recovery, CORS, tracing)
// // - US4: Application Lifecycle Management
// // - US5: Dependency Injection

// // MockDatabase simulates a database connection
// type MockDatabase struct {
// 	mu   sync.RWMutex
// 	data map[string]string
// }

// func (db *MockDatabase) Get(key string) (string, bool) {
// 	db.mu.RLock()
// 	defer db.mu.RUnlock()
// 	val, ok := db.data[key]
// 	return val, ok
// }

// func (db *MockDatabase) Set(key, value string) {
// 	db.mu.Lock()
// 	defer db.mu.Unlock()
// 	db.data[key] = value
// }

// // MockCache simulates a cache service
// type MockCache struct {
// 	mu   sync.RWMutex
// 	data map[string]string
// }

// func (c *MockCache) Get(key string) (string, bool) {
// 	c.mu.RLock()
// 	defer c.mu.RUnlock()
// 	val, ok := c.data[key]
// 	return val, ok
// }

// func (c *MockCache) Set(key, value string) {
// 	c.mu.Lock()
// 	defer c.mu.Unlock()
// 	c.data[key] = value
// }

// func main() {
// 	// US1: Application Initialization with full configuration
// 	app, err := server.NewApplication(
// 		server.WithPort(":8080"),
// 		server.WithTimeouts(30*time.Second, 30*time.Second, 30*time.Second),
// 		server.WithRecovery(true),
// 		server.WithLogging(true),
// 		server.WithTracing(true),
// 		server.WithCORSConfig(
// 			[]string{"http://localhost:3000", "https://example.com"},
// 			[]string{"GET", "POST", "PUT", "DELETE"},
// 			[]string{"Content-Type", "Authorization"},
// 		),
// 	)
// 	if err != nil {
// 		fmt.Printf("Failed to create application: %v\n", err)
// 		os.Exit(1)
// 	}

// 	// US5: Dependency Injection - Register database
// 	err = app.RegisterDependency("database", func() (interface{}, error) {
// 		fmt.Println("Initializing database connection...")
// 		db := &MockDatabase{
// 			data: make(map[string]string),
// 		}
// 		// Seed some data
// 		db.Set("user:1", "Alice")
// 		db.Set("user:2", "Bob")
// 		return db, nil
// 	}, func() error {
// 		fmt.Println("Closing database connection...")
// 		return nil
// 	})
// 	if err != nil {
// 		fmt.Printf("Failed to register database: %v\n", err)
// 		os.Exit(1)
// 	}

// 	// US5: Dependency Injection - Register cache
// 	err = app.RegisterDependency("cache", func() (interface{}, error) {
// 		fmt.Println("Initializing cache service...")
// 		return &MockCache{
// 			data: make(map[string]string),
// 		}, nil
// 	}, func() error {
// 		fmt.Println("Closing cache connection...")
// 		return nil
// 	})
// 	if err != nil {
// 		fmt.Printf("Failed to register cache: %v\n", err)
// 		os.Exit(1)
// 	}

// 	// US2: Route Registration - Root routes
// 	app.Get("/", func(w http.ResponseWriter, r *http.Request) {
// 		w.Header().Set("Content-Type", "application/json")
// 		json.NewEncoder(w).Encode(map[string]string{
// 			"message": "Chi App Builder - Advanced Example",
// 			"version": "1.0.0",
// 		})
// 	})

// 	app.Get("/health", func(w http.ResponseWriter, r *http.Request) {
// 		w.WriteHeader(http.StatusOK)
// 		w.Write([]byte("OK"))
// 	})

// 	// US2: Route Registration - API v1 group with dependency usage
// 	app.Group("/api/v1", func(r server.Router) {
// 		// User endpoints
// 		r.Get("/users/{id}", func(w http.ResponseWriter, r *http.Request) {
// 			// US5: Access dependency
// 			dbInterface, err := app.GetDependency("database")
// 			if err != nil {
// 				http.Error(w, "Database not available", http.StatusInternalServerError)
// 				return
// 			}
// 			db := dbInterface.(*MockDatabase)

// 			// Extract ID from URL (Chi's URL params would be used in real implementation)
// 			id := "user:1" // Simplified for example

// 			user, ok := db.Get(id)
// 			if !ok {
// 				http.Error(w, "User not found", http.StatusNotFound)
// 				return
// 			}

// 			w.Header().Set("Content-Type", "application/json")
// 			json.NewEncoder(w).Encode(map[string]string{
// 				"id":   id,
// 				"name": user,
// 			})
// 		})

// 		r.Post("/users", func(w http.ResponseWriter, r *http.Request) {
// 			// US5: Access multiple dependencies
// 			dbInterface, _ := app.GetDependency("database")
// 			cacheInterface, _ := app.GetDependency("cache")

// 			db := dbInterface.(*MockDatabase)
// 			cache := cacheInterface.(*MockCache)

// 			// Create new user
// 			db.Set("user:3", "Charlie")
// 			cache.Set("last_created", "user:3")

// 			w.WriteHeader(http.StatusCreated)
// 			w.Header().Set("Content-Type", "application/json")
// 			json.NewEncoder(w).Encode(map[string]string{
// 				"message": "User created",
// 				"id":      "user:3",
// 			})
// 		})

// 		r.Get("/cache/stats", func(w http.ResponseWriter, r *http.Request) {
// 			cacheInterface, err := app.GetDependency("cache")
// 			if err != nil {
// 				http.Error(w, "Cache not available", http.StatusInternalServerError)
// 				return
// 			}
// 			cache := cacheInterface.(*MockCache)

// 			lastCreated, ok := cache.Get("last_created")
// 			if !ok {
// 				lastCreated = "none"
// 			}

// 			w.Header().Set("Content-Type", "application/json")
// 			json.NewEncoder(w).Encode(map[string]string{
// 				"last_created": lastCreated,
// 			})
// 		})
// 	})

// 	// US2: Route Registration - Admin group
// 	app.Group("/admin", func(r server.Router) {
// 		r.Get("/stats", func(w http.ResponseWriter, r *http.Request) {
// 			w.Header().Set("Content-Type", "application/json")
// 			json.NewEncoder(w).Encode(map[string]interface{}{
// 				"uptime": "5m",
// 				"routes": 7,
// 			})
// 		})
// 	})

// 	// US4: Application Lifecycle - Start server
// 	if err := app.Start(); err != nil {
// 		fmt.Printf("Failed to start server: %v\n", err)
// 		os.Exit(1)
// 	}

// 	fmt.Println("Advanced example server started on :8080")
// 	fmt.Println("Try these endpoints:")
// 	fmt.Println("  GET  http://localhost:8080/")
// 	fmt.Println("  GET  http://localhost:8080/health")
// 	fmt.Println("  GET  http://localhost:8080/api/v1/users/1")
// 	fmt.Println("  POST http://localhost:8080/api/v1/users")
// 	fmt.Println("  GET  http://localhost:8080/api/v1/cache/stats")
// 	fmt.Println("  GET  http://localhost:8080/admin/stats")
// 	fmt.Println("\nPress Ctrl+C to stop")

// 	// US4: Application Lifecycle - Wait for interrupt signal
// 	quit := make(chan os.Signal, 1)
// 	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
// 	<-quit

// 	fmt.Println("\nShutting down server...")

// 	// US4: Application Lifecycle - Graceful shutdown
// 	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
// 	defer cancel()

// 	if err := app.Shutdown(ctx); err != nil {
// 		fmt.Printf("Server forced to shutdown: %v\n", err)
// 		os.Exit(1)
// 	}

// 	fmt.Println("Server exited gracefully")
// 	fmt.Println("Dependencies cleaned up in reverse order")
// }
