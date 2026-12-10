package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Fake token validator for testing middleware.
type mockTokenValidator struct {
	userID int64
	err    error
}

func (m mockTokenValidator) ValidateToken(token string) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}

	return m.userID, nil
}

// Test missing, malformed and invalid authorization headers.
func TestRequireAuth_Unauthorized(t *testing.T) {
	tests := []struct {
		name       string
		authHeader string
		validator  mockTokenValidator
	}{
		{
			name:       "missing authorization header",
			authHeader: "",
			validator:  mockTokenValidator{},
		},
		{
			name:       "malformed authorization header",
			authHeader: "InvalidToken",
			validator:  mockTokenValidator{},
		},
		{
			name:       "invalid token",
			authHeader: "Bearer invalid-token",
			validator: mockTokenValidator{
				err: errors.New("invalid token"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nextCalled := false

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
			})

			handler := RequireAuth(tt.validator)(next)

			req := httptest.NewRequest(http.MethodGet, "/bookmarks", nil)
			req.Header.Set("Authorization", tt.authHeader)

			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, req)

			if recorder.Code != http.StatusUnauthorized {
				t.Errorf(
					"expected status %d, got %d",
					http.StatusUnauthorized,
					recorder.Code,
				)
			}

			if nextCalled {
				t.Error("next handler should not be called")
			}
		})
	}
}

// Test successful authentication and user ID in context.
func TestRequireAuth_ValidToken(t *testing.T) {
	const expectedUserID int64 = 42

	validator := mockTokenValidator{
		userID: expectedUserID,
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())

		if !ok {
			t.Error("expected user ID in request context")
			return
		}

		if userID != expectedUserID {
			t.Errorf(
				"expected user ID %d, got %d",
				expectedUserID,
				userID,
			)
		}

		w.WriteHeader(http.StatusOK)
	})

	handler := RequireAuth(validator)(next)

	req := httptest.NewRequest(http.MethodGet, "/bookmarks", nil)
	req.Header.Set("Authorization", "Bearer valid-token")

	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusOK,
			recorder.Code,
		)
	}
}

// Test Bearer token extraction.
func TestExtractBearerToken(t *testing.T) {
	tests := []struct {
		name        string
		header      string
		expected    string
		expectError bool
	}{
		{
			name:     "valid bearer token",
			header:   "Bearer abc123",
			expected: "abc123",
		},
		{
			name:        "missing token",
			header:      "",
			expectError: true,
		},
		{
			name:        "wrong scheme",
			header:      "Basic abc123",
			expectError: true,
		},
		{
			name:        "missing bearer token value",
			header:      "Bearer",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := extractBearerToken(tt.header)

			if tt.expectError {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if token != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, token)
			}
		})
	}
}
