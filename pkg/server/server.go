package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/yourorg/go-platform/pkg/httputils"
	"github.com/yourorg/go-platform/pkg/logger"
)

// Config holds server configuration
type Config struct {
	Port           int
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	IdleTimeout    time.Duration
	EnableCORS     bool
	EnableRecovery bool
	CertFile       string
	KeyFile        string
}

// Server wraps http.Server with additional features
type Server struct {
	config  Config
	server  *http.Server
	mux     *http.ServeMux
	log     *logger.Logger
	handler http.Handler
}

// New creates a new server instance with default configuration
func New(config Config, log *logger.Logger) *Server {
	// Set default timeouts
	if config.ReadTimeout == 0 {
		config.ReadTimeout = 15 * time.Second
	}
	if config.WriteTimeout == 0 {
		config.WriteTimeout = 15 * time.Second
	}
	if config.IdleTimeout == 0 {
		config.IdleTimeout = 60 * time.Second
	}

	mux := http.NewServeMux()

	// Register default health check endpoint
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":    "ok",
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	srv := &Server{
		config: config,
		mux:    mux,
		log:    log,
	}

	return srv
}

// Handle registers a handler for the given pattern
func (s *Server) Handle(pattern string, handler http.Handler) {
	s.mux.Handle(pattern, handler)
}

// SetHandler sets a custom handler for the server
// This replaces the default mux
func (s *Server) SetHandler(handler http.Handler) {
	s.handler = handler
}

// Start starts the HTTP server
// This blocks until the server is shut down
func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.config.Port)

	// Build handler chain with middleware
	var handler http.Handler
	if s.handler != nil {
		handler = s.handler
	} else {
		handler = s.mux
	}

	// Apply middleware if enabled
	if s.config.EnableCORS {
		handler = httputils.CORSMiddleware(handler)
	}

	if s.config.EnableRecovery {
		handler = httputils.RecoveryMiddleware(handler)
	}

	// Create http.Server
	s.server = &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  s.config.ReadTimeout,
		WriteTimeout: s.config.WriteTimeout,
		IdleTimeout:  s.config.IdleTimeout,
	}

	s.log.Info("starting server", "port", s.config.Port)

	// Start with or without TLS
	if s.config.CertFile != "" && s.config.KeyFile != "" {
		return s.server.ListenAndServeTLS(s.config.CertFile, s.config.KeyFile)
	}

	return s.server.ListenAndServe()
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	if s.server == nil {
		return nil
	}

	s.log.Info("shutting down server")
	return s.server.Shutdown(ctx)
}
