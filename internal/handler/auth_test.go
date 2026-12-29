package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Ganesh-12-spec/Linkboard/internal/repository"
	"github.com/Ganesh-12-spec/Linkboard/internal/service"
)

type mockUserService struct {
	createUser func(ctx context.Context, name, email, password string) (repository.User, error)
	login      func(ctx context.Context, email, password string) (repository.User, error)
}

func (m *mockUserService) CreateUser(
	ctx context.Context,
	name, email, password string,
) (repository.User, error) {
	return m.createUser(ctx, name, email, password)
}

func (m *mockUserService) Login(
	ctx context.Context,
	email, password string,
) (repository.User, error) {
	return m.login(ctx, email, password)
}

type mockTokenGenerator struct {
	generateToken func(userID int64) (string, error)
}

func (m *mockTokenGenerator) GenerateToken(userID int64) (string, error) {
	return m.generateToken(userID)
}

func TestAuthHandler_Register(t *testing.T) {
	createdAt := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		body           string
		serviceError   error
		expectedStatus int
	}{
		{
			name:           "successful registration",
			body:           `{"name":"Ganesh","email":"ganesh@example.com","password":"password123"}`,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "invalid JSON",
			body:           `{"name":`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "missing required field",
			body:           `{"name":"Ganesh","email":"ganesh@example.com"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "service error",
			body:           `{"name":"Ganesh","email":"ganesh@example.com","password":"password123"}`,
			serviceError:   errors.New("database failure"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &mockUserService{
				createUser: func(
					ctx context.Context,
					name, email, password string,
				) (repository.User, error) {
					if tt.serviceError != nil {
						return repository.User{}, tt.serviceError
					}

					if name != "Ganesh" || email != "ganesh@example.com" ||
						password != "password123" {
						t.Errorf("unexpected service arguments: %q %q %q",
							name, email, password)
					}

					return repository.User{
						ID:        1,
						Name:      "Ganesh",
						Email:     "ganesh@example.com",
						CreatedAt: createdAt,
					}, nil
				},
			}

			h := NewAuthHandler(mockService, &mockTokenGenerator{})

			req := httptest.NewRequest(
				http.MethodPost,
				"/register",
				bytes.NewBufferString(tt.body),
			)
			rec := httptest.NewRecorder()

			h.Register(rec, req)

			if rec.Code != tt.expectedStatus {
				t.Fatalf("expected status %d, got %d; body: %s",
					tt.expectedStatus, rec.Code, rec.Body.String())
			}

			if tt.expectedStatus == http.StatusCreated {
				if got := rec.Header().Get("Content-Type"); got != "application/json" {
					t.Errorf("expected application/json, got %q", got)
				}

				var response RegisterResponse
				if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if response.ID != 1 || response.Name != "Ganesh" {
					t.Errorf("unexpected response: %+v", response)
				}
			}
		})
	}
}

func TestAuthHandler_Login(t *testing.T) {
	createdAt := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		body           string
		loginError     error
		tokenError     error
		expectedStatus int
	}{
		{
			name:           "successful login",
			body:           `{"email":"ganesh@example.com","password":"password123"}`,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid JSON",
			body:           `{"email":`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "missing required field",
			body:           `{"email":"ganesh@example.com"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid credentials",
			body:           `{"email":"ganesh@example.com","password":"wrong"}`,
			loginError:     service.ErrInvalidCredentials,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "unexpected service error",
			body:           `{"email":"ganesh@example.com","password":"password123"}`,
			loginError:     errors.New("database failure"),
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:           "token generation failure",
			body:           `{"email":"ganesh@example.com","password":"password123"}`,
			tokenError:     errors.New("token failure"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &mockUserService{
				login: func(
					ctx context.Context,
					email, password string,
				) (repository.User, error) {
					if tt.loginError != nil {
						return repository.User{}, tt.loginError
					}

					return repository.User{
						ID:        1,
						Name:      "Ganesh",
						Email:     "ganesh@example.com",
						CreatedAt: createdAt,
					}, nil
				},
			}

			mockToken := &mockTokenGenerator{
				generateToken: func(userID int64) (string, error) {
					if userID != 1 {
						t.Errorf("expected user ID 1, got %d", userID)
					}

					if tt.tokenError != nil {
						return "", tt.tokenError
					}

					return "test-jwt-token", nil
				},
			}

			h := NewAuthHandler(mockService, mockToken)

			req := httptest.NewRequest(
				http.MethodPost,
				"/login",
				bytes.NewBufferString(tt.body),
			)
			rec := httptest.NewRecorder()

			h.Login(rec, req)

			if rec.Code != tt.expectedStatus {
				t.Fatalf("expected status %d, got %d; body: %s",
					tt.expectedStatus, rec.Code, rec.Body.String())
			}

			if tt.expectedStatus == http.StatusOK {
				var response LoginResponse
				if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if response.Token != "test-jwt-token" {
					t.Errorf("unexpected token: %q", response.Token)
				}

				if response.ID != 1 || response.Email != "ganesh@example.com" {
					t.Errorf("unexpected response: %+v", response)
				}
			}
		})
	}
}
