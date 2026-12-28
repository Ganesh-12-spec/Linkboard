package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ganesh-12-spec/Linkboard/internal/auth"
	"github.com/Ganesh-12-spec/Linkboard/internal/database"
	"github.com/Ganesh-12-spec/Linkboard/internal/handler"
	"github.com/Ganesh-12-spec/Linkboard/internal/middleware"
	"github.com/Ganesh-12-spec/Linkboard/internal/repository"
	"github.com/Ganesh-12-spec/Linkboard/internal/service"
)

func main() {
	// Step 1: Configure structured logger.
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)
	slog.SetDefault(logger)

	if err := run(); err != nil {
		slog.Error("Linkboard exited with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Step 2: Read database configuration.
	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		return fmt.Errorf("DATABASE_URL environment variable is required")
	}

	// Step 3: Read JWT configuration.
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return fmt.Errorf("JWT_SECRET environment variable is required")
	}

	jwtTTLValue := os.Getenv("JWT_TTL")
	if jwtTTLValue == "" {
		return fmt.Errorf("JWT_TTL environment variable is required")
	}

	jwtTTL, err := time.ParseDuration(jwtTTLValue)
	if err != nil {
		return fmt.Errorf("invalid JWT_TTL: %w", err)
	}

	// Step 4: Initialize database connection.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	pool, err := database.NewPool(ctx, connString)
	if err != nil {
		return fmt.Errorf("database startup failed: %w", err)
	}
	defer pool.Close()

	slog.Info("connected to PostgreSQL")

	// Step 5: Initialize JWT manager.
	jwtManager, err := auth.NewJWTManager(jwtSecret, jwtTTL)
	if err != nil {
		return fmt.Errorf("JWT manager initialization failed: %w", err)
	}

	// Step 6: Initialize repositories and services.
	userRepo := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepo)

	// Step 7: Initialize handlers.
	bookmarkHandler := handler.NewBookmarkHandler(pool)

	authHandler := handler.NewAuthHandler(
		userService,
		jwtManager,
	)

	// Step 8: Initialize authentication middleware.
	authMiddleware := middleware.RequireAuth(jwtManager)

	// Step 9: Register routes.
	mux := http.NewServeMux()

	// Public routes: no JWT required.
	mux.HandleFunc("POST /auth.go/register", authHandler.Register)
	mux.HandleFunc("POST /auth.go/login", authHandler.Login)

	// Protected routes: valid JWT required.
	mux.Handle(
		"GET /bookmarks",
		authMiddleware(http.HandlerFunc(bookmarkHandler.ListBookmarks)),
	)

	mux.Handle(
		"GET /bookmarks/{id}",
		authMiddleware(http.HandlerFunc(bookmarkHandler.GetBookmark)),
	)

	mux.Handle(
		"POST /bookmarks",
		authMiddleware(http.HandlerFunc(bookmarkHandler.CreateBookmark)),
	)

	mux.Handle(
		"PUT /bookmarks/{id}",
		authMiddleware(http.HandlerFunc(bookmarkHandler.UpdateBookmark)),
	)

	mux.Handle(
		"DELETE /bookmarks/{id}",
		authMiddleware(http.HandlerFunc(bookmarkHandler.DeleteBookmark)),
	)

	mux.Handle(
		"POST /bookmarks/{id}/tags",
		authMiddleware(http.HandlerFunc(bookmarkHandler.AddTagToBookmark)),
	)

	// Serve frontend.
	mux.Handle("/", http.FileServer(http.Dir("frontend")))

	// Step 10: Configure HTTP server with middleware and timeouts.
	server := &http.Server{
		Addr: ":8080",

		// RequestID runs first, then Logging, then the router.
		Handler: middleware.RequestID(
			middleware.Logging(mux),
		),

		// HTTP server timeouts.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Step 11: Listen for operating system shutdown signals.
	signalCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Step 12: Start HTTP server in a separate goroutine.
	serverErrors := make(chan error, 1)

	go func() {
		slog.Info(
			"Linkboard server starting",
			"address", server.Addr,
		)

		serverErrors <- server.ListenAndServe()
	}()

	// Step 13: Wait for either a server error or shutdown signal.
	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server error: %w", err)
		}
		return nil

	case <-signalCtx.Done():
		slog.Info("shutdown signal received")
	}

	// Step 14: Allow ongoing requests up to 10 seconds to finish.
	shutdownCtx, cancelShutdown := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error(
			"graceful shutdown failed; forcing server close",
			"error", err,
		)

		// Force-close connections if graceful shutdown times out.
		closeErr := server.Close()

		// Wait for the ListenAndServe goroutine to return.
		<-serverErrors

		if closeErr != nil {
			return fmt.Errorf(
				"graceful shutdown failed: %w; force close failed: %v",
				err,
				closeErr,
			)
		}

		return fmt.Errorf("graceful shutdown timed out: %w", err)
	}

	// Wait for ListenAndServe to finish.
	err = <-serverErrors
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server stopped unexpectedly: %w", err)
	}

	slog.Info("Linkboard server stopped gracefully")

	return nil
}
