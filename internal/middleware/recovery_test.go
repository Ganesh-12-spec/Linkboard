package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRecovery(t *testing.T) {

	// Create a handler that deliberately panics.
	panicHandler := http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		panic("something went wrong")
	})

	// Wrap the panic handler with Recovery middleware.
	handler := Recovery(panicHandler)

	// Create a fake HTTP request.
	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	// Create a recorder to capture the response.
	recorder := httptest.NewRecorder()

	// Execute the middleware.
	handler.ServeHTTP(recorder, req)

	// Verify that recovery returned HTTP 500.
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}

	// Verify the error response body.
	expected := "internal server error\n"
	if recorder.Body.String() != expected {
		t.Fatalf(
			"expected body %q, got %q",
			expected,
			recorder.Body.String(),
		)
	}
}
