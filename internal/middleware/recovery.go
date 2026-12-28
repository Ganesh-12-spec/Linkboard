package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"
)

// Recovery catches panics from downstream HTTP handlers.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// defer runs when this function returns.
		// It also runs when a panic starts unwinding this goroutine.
		defer func() {

			// recover catches the panic value.
			if recovered := recover(); recovered != nil {

				// Log the panic and stack trace for debugging.
				slog.Error(
					"panic recovered",
					"error", recovered,
					"stack", string(debug.Stack()),
				)

				// Send a generic error response to the client.
				http.Error(
					w,
					"internal server error",
					http.StatusInternalServerError,
				)
			}
		}()

		// Execute the next handler.
		next.ServeHTTP(w, r)
	})
}
