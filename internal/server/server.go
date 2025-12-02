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

	"contact-manager/internal/repository"
)

// Start starts the HTTP server with graceful shutdown
func Start(addr string) error {
	// Initialize repository (REUSES CLI factory!)
	repo, err := repository.NewSQLite("")
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer repo.Close()

	// Create router and register routes
	mux := http.NewServeMux()
	setupRoutes(mux, repo)

	// Apply CORS middleware to all routes
	handler := corsMiddleware(mux)

	// Configure server with timeouts
	srv := &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Channel for server errors
	serverErrors := make(chan error, 1)

	// Start server in goroutine
	go func() {
		log.Printf("Server running on http://%s\n", addr)
		log.Println("Press Ctrl+C to stop")
		serverErrors <- srv.ListenAndServe()
	}()

	// Channel for OS signals (Ctrl+C)
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Block until signal or error received
	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)

	case sig := <-shutdown:
		log.Printf("\nReceived signal: %v. Starting graceful shutdown...", sig)

		// Context with timeout for shutdown
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Graceful shutdown: wait for ongoing requests
		if err := srv.Shutdown(ctx); err != nil {
			// Force close on timeout
			srv.Close()
			return fmt.Errorf("forced shutdown: %w", err)
		}

		log.Println("Server stopped gracefully")
	}

	return nil
}
