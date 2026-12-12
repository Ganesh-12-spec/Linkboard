package main

import (
	"context"
	"errors"
	"log"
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
	// Step 1: Read database configuration.
	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	// Step 2: Read JWT configuration.
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET environment variable is required")
	}

	jwtTTLValue := os.Getenv("JWT_TTL")
	if jwtTTLValue == "" {
		log.Fatal("JWT_TTL environment variable is required")
	}

	jwtTTL, err := time.ParseDuration(jwtTTLValue)
	if err != nil {
		log.Fatalf("invalid JWT_TTL: %v", err)
	}

	// Step 3: Initialize database connection.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	pool, err := database.NewPool(ctx, connString)
	if err != nil {
		log.Fatalf("database startup failed: %v", err)
	}
	defer pool.Close()

	log.Println("Connected to PostgreSQL")

	// Step 4: Initialize JWT manager.
	jwtManager, err := auth.NewJWTManager(jwtSecret, jwtTTL)
	if err != nil {
		log.Fatalf("JWT manager initialization failed: %v", err)
	}

	// Step 5: Initialize repositories and services.
	userRepo := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepo)

	// Step 6: Initialize handlers.
	bookmarkHandler := handler.NewBookmarkHandler(pool)

	authHandler := handler.NewAuthHandler(
		userService,
		jwtManager,
	)

	// Step 7: Initialize authentication middleware.
	authMiddleware := middleware.RequireAuth(jwtManager)

	// Step 8: Register routes.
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

	// Serve frontend.
	mux.Handle("/", http.FileServer(http.Dir("frontend")))

	mux.Handle("POST /bookmarks/{id}/tags", authMiddleware(http.HandlerFunc(bookmarkHandler.AddTagToBookmark)))

	// Step 9: Start HTTP server.
	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Linkboard server starting on :8080")

	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}
