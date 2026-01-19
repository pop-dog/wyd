package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pop-dog/wyd/internal/config"
	"github.com/pop-dog/wyd/internal/database"
)

// Server represents the HTTP server.
type Server struct {
	config *config.Config
	server *http.Server
}

// New creates a new server instance.
func New(cfg *config.Config) *Server {
	return &Server{
		config: cfg,
	}
}

// Start initializes and starts the HTTP server.
func (s *Server) Start() error {
	// Run database migrations
	log.Println("Running database migrations...")
	if err := database.RunMigrations(&s.config.Database); err != nil {
		return fmt.Errorf("failed to run database migrations: %w", err)
	}
	log.Println("Database migrations completed successfully")

	// Set up routes
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.healthHandler)

	s.server = &http.Server{
		Addr:    fmt.Sprintf("%s:%s", s.config.Server.Host, s.config.Server.Port),
		Handler: mux,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on %s", s.server.Addr)
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server shutting down...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("server forced to shutdown: %w", err)
	}

	log.Println("Server exited")
	return nil
}

// healthHandler provides a basic health check endpoint.
func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}