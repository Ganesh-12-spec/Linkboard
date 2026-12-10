package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

var ErrInvalidToken = errors.New("invalid authorization token")

// TokenValidator defines the JWT validation method
// required by this middleware.
type TokenValidator interface {
	ValidateToken(tokenString string) (int64, error)
}

// Private key type for storing user ID in context.
type contextKey struct{}

var userIDKey = contextKey{}

// Extracts the JWT from the Authorization header.
func extractBearerToken(authHeader string) (string, error) {
	if authHeader == "" {
		return "", ErrInvalidToken
	}

	const prefix = "Bearer"

	stringParts := strings.Fields(authHeader)

	if len(stringParts) != 2 ||
		!strings.EqualFold(stringParts[0], prefix) {
		return "", ErrInvalidToken
	}

	return stringParts[1], nil
}

// RequireAuth authenticates incoming HTTP requests.
func RequireAuth(jwtManager TokenValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// 1. Get Authorization header.
			authHeader := r.Header.Get("Authorization")

			// 2. Extract Bearer token.
			tokenString, err := extractBearerToken(authHeader)
			if err != nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			// 3. Validate JWT and extract user ID.
			userID, err := jwtManager.ValidateToken(tokenString)
			if err != nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			// 4. Store user ID in request context.
			ctx := context.WithValue(r.Context(), userIDKey, userID)

			// 5. Pass authenticated request to next handler.
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFromContext retrieves the authenticated user ID.
func UserIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDKey).(int64)
	return userID, ok
}
