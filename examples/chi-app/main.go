package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourorg/go-platform/pkg/server"
)

func main() {
	// Create application with configuration
	app, err := server.NewApplication(
		server.WithPort(":8080"),
		server.WithTimeouts(30*time.Second, 30*time.Second, 30*time.Second),
		server.WithRecovery(true),
		server.WithLogging(true),
		server.WithTracing(true),
	)
	if err != nil {
		fmt.Printf("Failed to create application: %v\n", err)
		os.Exit(1)
	}

	// Register routes
	app.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, Chi App Builder!"))
	})

	app.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Register route group
	app.Group("/api/v1", func(r server.Router) {
		r.Get("/users", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("List users"))
		})
		r.Post("/users", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Create user"))
		})
	})

	// Start server in background
	go func() {
		if err := app.Start(); err != nil {
			fmt.Printf("Failed to start server: %v\n", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.Shutdown(ctx); err != nil {
		fmt.Printf("Server forced to shutdown: %v\n", err)
	}

	fmt.Println("Server exited")
}
