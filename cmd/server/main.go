package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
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

	// Step 2: Read database configuration.
	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		slog.Error("DATABASE_URL environment variable is required")
		os.Exit(1)
	}

	// Step 3: Read JWT configuration.
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		slog.Error("JWT_SECRET environment variable is required")
		os.Exit(1)
	}

	jwtTTLValue := os.Getenv("JWT_TTL")
	if jwtTTLValue == "" {
		slog.Error("JWT_TTL environment variable is required")
		os.Exit(1)
	}

	jwtTTL, err := time.ParseDuration(jwtTTLValue)
	if err != nil {
		slog.Error("invalid JWT_TTL", "error", err)
		os.Exit(1)
	}

	// Step 4: Initialize database connection.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	pool, err := database.NewPool(ctx, connString)
	if err != nil {
		slog.Error("database startup failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	slog.Info("connected to PostgreSQL")

	// Step 5: Initialize JWT manager.
	jwtManager, err := auth.NewJWTManager(jwtSecret, jwtTTL)
	if err != nil {
		slog.Error("JWT manager initialization failed", "error", err)
		os.Exit(1)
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

		// Limit how long the server waits for incoming requests.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,

		// Limit how long the server allows writing responses.
		WriteTimeout: 30 * time.Second,

		// Limit how long keep-alive connections remain idle.
		IdleTimeout: 60 * time.Second,
	}

	slog.Info(
		"Linkboard server starting",
		"address", server.Addr,
	)

	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
