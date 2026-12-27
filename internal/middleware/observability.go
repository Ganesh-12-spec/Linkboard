package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

// Private context key: prevents collisions with other packages.
type requestIDKey struct{}

// RequestIDFromContext retrieves the ID assigned to this request.
func RequestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDKey{}).(string)
	return requestID
}

// RequestID generates a unique ID and attaches it to the request.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Generate 16 cryptographically random bytes.
		var id [16]byte
		if _, err := rand.Read(id[:]); err != nil {
			slog.Error("failed to generate request ID", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		// Convert bytes into a hexadecimal string.
		requestID := hex.EncodeToString(id[:])

		// Return the ID to the client in the HTTP response.
		w.Header().Set("X-Request-ID", requestID)

		// Store the ID in request context for downstream middleware.
		ctx := context.WithValue(r.Context(), requestIDKey{}, requestID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Logging records information about each completed HTTP request.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap ResponseWriter to capture the HTTP status code.
		recorder := &statusRecorder{ResponseWriter: w}

		next.ServeHTTP(recorder, r)

		// Log request details after the handler finishes.
		slog.Info(
			"request completed",
			"request_id", RequestIDFromContext(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.statusCode,
			"duration", time.Since(start),
		)
	})
}

// statusRecorder captures the status written by the handler.
type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader records the first response status.
func (recorder *statusRecorder) WriteHeader(code int) {
	if recorder.statusCode != 0 {
		return
	}

	recorder.statusCode = code
	recorder.ResponseWriter.WriteHeader(code)
}

// Write defaults the response status to 200 when necessary.
func (recorder *statusRecorder) Write(body []byte) (int, error) {
	if recorder.statusCode == 0 {
		recorder.WriteHeader(http.StatusOK)
	}

	return recorder.ResponseWriter.Write(body)
}
