package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Ganesh-12-spec/Linkboard/internal/middleware"
	"github.com/Ganesh-12-spec/Linkboard/internal/service"
	"github.com/jackc/pgx/v5"
)

type mockBookmarkService struct {
	listBookmarks  func(context.Context, int64, string, string, int64, int64) ([]service.Bookmark, bool, error)
	createBookmark func(context.Context, int64, string, string) (service.Bookmark, error)
	getBookmark    func(context.Context, int64, int64) (service.Bookmark, error)
	updateBookmark func(context.Context, int64, int64, string, string) (service.Bookmark, error)
	deleteBookmark func(context.Context, int64, int64) error
	addTag         func(context.Context, int64, int64, string) error
}

func (m *mockBookmarkService) ListBookmarks(ctx context.Context, userID int64, tag, search string, limit, offset int64) ([]service.Bookmark, bool, error) {
	return m.listBookmarks(ctx, userID, tag, search, limit, offset)
}

func (m *mockBookmarkService) CreateBookmark(ctx context.Context, userID int64, title, url string) (service.Bookmark, error) {
	return m.createBookmark(ctx, userID, title, url)
}

func (m *mockBookmarkService) GetBookmark(ctx context.Context, userID, id int64) (service.Bookmark, error) {
	return m.getBookmark(ctx, userID, id)
}

func (m *mockBookmarkService) UpdateBookmark(ctx context.Context, userID, id int64, title, url string) (service.Bookmark, error) {
	return m.updateBookmark(ctx, userID, id, title, url)
}

func (m *mockBookmarkService) DeleteBookmark(ctx context.Context, userID, id int64) error {
	return m.deleteBookmark(ctx, userID, id)
}

func (m *mockBookmarkService) AddTagToBookmark(ctx context.Context, userID, bookmarkID int64, tagName string) error {
	return m.addTag(ctx, userID, bookmarkID, tagName)
}

type mockTokenValidator struct{}

func (m *mockTokenValidator) ValidateToken(token string) (int64, error) {
	if token != "test-token" {
		return 0, middleware.ErrInvalidToken
	}
	return 1, nil
}

func performAuthenticatedRequest(method, target, body string, handler http.HandlerFunc) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer test-token")

	rec := httptest.NewRecorder()

	authenticatedHandler := middleware.RequireAuth(
		&mockTokenValidator{},
	)(http.HandlerFunc(handler))

	authenticatedHandler.ServeHTTP(rec, req)

	return rec
}

func TestBookmarkHandler_CreateBookmark(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		serviceError   error
		expectedStatus int
	}{
		{"successful creation", `{"title":"Go documentation","url":"https://go.dev"}`, nil, http.StatusCreated},
		{"invalid JSON", `{"title":`, nil, http.StatusBadRequest},
		{"missing title", `{"title":"","url":"https://go.dev"}`, nil, http.StatusBadRequest},
		{"invalid URL", `{"title":"Go documentation","url":"ftp://go.dev"}`, nil, http.StatusBadRequest},
		{"service error", `{"title":"Go documentation","url":"https://go.dev"}`, errors.New("database failure"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockBookmarkService{
				createBookmark: func(ctx context.Context, userID int64, title, url string) (service.Bookmark, error) {
					if userID != 1 {
						t.Errorf("expected user ID 1, got %d", userID)
					}

					if tt.serviceError != nil {
						return service.Bookmark{}, tt.serviceError
					}

					return service.Bookmark{
						ID:    10,
						Title: title,
						URL:   url,
					}, nil
				},
			}

			h := NewBookmarkHandlerWithService(mock)

			rec := performAuthenticatedRequest(
				http.MethodPost,
				"/bookmarks",
				tt.body,
				h.CreateBookmark,
			)

			if rec.Code != tt.expectedStatus {
				t.Fatalf("expected status %d, got %d; body: %s",
					tt.expectedStatus, rec.Code, rec.Body.String())
			}

			if tt.expectedStatus == http.StatusCreated {
				var response BookmarkResponse

				if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if response.ID != 10 || response.Title != "Go documentation" {
					t.Errorf("unexpected response: %+v", response)
				}
			}
		})
	}
}

func TestBookmarkHandler_ListBookmarks(t *testing.T) {
	t.Run("successful listing with pagination", func(t *testing.T) {
		mock := &mockBookmarkService{
			listBookmarks: func(ctx context.Context, userID int64, tag, search string, limit, offset int64) ([]service.Bookmark, bool, error) {
				if userID != 1 || limit != 5 || offset != 10 {
					t.Errorf("unexpected arguments: userID=%d limit=%d offset=%d",
						userID, limit, offset)
				}

				return []service.Bookmark{
					{ID: 10, Title: "Go", URL: "https://go.dev"},
				}, true, nil
			},
		}

		h := NewBookmarkHandlerWithService(mock)

		rec := performAuthenticatedRequest(
			http.MethodGet,
			"/bookmarks?limit=5&offset=10",
			"",
			h.ListBookmarks,
		)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d; body: %s",
				rec.Code, rec.Body.String())
		}

		var response ListBookmarksResponse

		if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if len(response.Data) != 1 || response.Data[0].ID != 10 {
			t.Errorf("unexpected bookmark data: %+v", response.Data)
		}

		if response.Pagination.Limit != 5 ||
			response.Pagination.Offset != 10 ||
			!response.Pagination.HasMore {
			t.Errorf("unexpected pagination: %+v", response.Pagination)
		}
	})

	t.Run("invalid limit", func(t *testing.T) {
		h := NewBookmarkHandlerWithService(&mockBookmarkService{})

		rec := performAuthenticatedRequest(
			http.MethodGet,
			"/bookmarks?limit=500",
			"",
			h.ListBookmarks,
		)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}
	})

	t.Run("service error", func(t *testing.T) {
		mock := &mockBookmarkService{
			listBookmarks: func(ctx context.Context, userID int64, tag, search string, limit, offset int64) ([]service.Bookmark, bool, error) {
				return nil, false, errors.New("database failure")
			},
		}

		h := NewBookmarkHandlerWithService(mock)

		rec := performAuthenticatedRequest(
			http.MethodGet,
			"/bookmarks",
			"",
			h.ListBookmarks,
		)

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("expected status 500, got %d", rec.Code)
		}
	})
}

func TestBookmarkHandler_GetBookmark(t *testing.T) {
	t.Run("successful retrieval", func(t *testing.T) {
		mock := &mockBookmarkService{
			getBookmark: func(ctx context.Context, userID, id int64) (service.Bookmark, error) {
				if userID != 1 || id != 10 {
					t.Errorf("unexpected arguments: userID=%d id=%d", userID, id)
				}

				return service.Bookmark{
					ID:    10,
					Title: "Go",
					URL:   "https://go.dev",
				}, nil
			},
		}

		h := NewBookmarkHandlerWithService(mock)

		req := httptest.NewRequest(http.MethodGet, "/bookmarks/10", nil)
		req.SetPathValue("id", "10")
		req.Header.Set("Authorization", "Bearer test-token")

		rec := httptest.NewRecorder()

		middleware.RequireAuth(&mockTokenValidator{})(http.HandlerFunc(h.GetBookmark)).
			ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d; body: %s",
				rec.Code, rec.Body.String())
		}
	})

	t.Run("invalid ID", func(t *testing.T) {
		h := NewBookmarkHandlerWithService(&mockBookmarkService{})

		req := httptest.NewRequest(http.MethodGet, "/bookmarks/abc", nil)
		req.SetPathValue("id", "abc")
		req.Header.Set("Authorization", "Bearer test-token")

		rec := httptest.NewRecorder()

		middleware.RequireAuth(&mockTokenValidator{})(http.HandlerFunc(h.GetBookmark)).
			ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d; body: %s",
				rec.Code, rec.Body.String())
		}
	})

	t.Run("bookmark not found", func(t *testing.T) {
		mock := &mockBookmarkService{
			getBookmark: func(ctx context.Context, userID, id int64) (service.Bookmark, error) {
				return service.Bookmark{}, pgx.ErrNoRows
			},
		}

		h := NewBookmarkHandlerWithService(mock)

		req := httptest.NewRequest(http.MethodGet, "/bookmarks/99", nil)
		req.SetPathValue("id", "99")
		req.Header.Set("Authorization", "Bearer test-token")

		rec := httptest.NewRecorder()

		middleware.RequireAuth(&mockTokenValidator{})(http.HandlerFunc(h.GetBookmark)).
			ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status 404, got %d", rec.Code)
		}
	})
}

func TestBookmarkHandler_UpdateBookmark(t *testing.T) {
	mock := &mockBookmarkService{
		updateBookmark: func(ctx context.Context, userID, id int64, title, url string) (service.Bookmark, error) {
			if userID != 1 || id != 10 {
				t.Errorf("unexpected IDs: userID=%d id=%d", userID, id)
			}

			return service.Bookmark{
				ID:    id,
				Title: title,
				URL:   url,
			}, nil
		},
	}

	h := NewBookmarkHandlerWithService(mock)

	req := httptest.NewRequest(
		http.MethodPut,
		"/bookmarks/10",
		strings.NewReader(`{"title":"Updated Go","url":"https://go.dev"}`),
	)
	req.SetPathValue("id", "10")
	req.Header.Set("Authorization", "Bearer test-token")

	rec := httptest.NewRecorder()

	middleware.RequireAuth(&mockTokenValidator{})(http.HandlerFunc(h.UpdateBookmark)).
		ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d; body: %s",
			rec.Code, rec.Body.String())
	}
}

func TestBookmarkHandler_DeleteBookmark(t *testing.T) {
	mock := &mockBookmarkService{
		deleteBookmark: func(ctx context.Context, userID, id int64) error {
			if userID != 1 || id != 10 {
				t.Errorf("unexpected IDs: userID=%d id=%d", userID, id)
			}

			return nil
		},
	}

	h := NewBookmarkHandlerWithService(mock)

	req := httptest.NewRequest(http.MethodDelete, "/bookmarks/10", nil)
	req.SetPathValue("id", "10")
	req.Header.Set("Authorization", "Bearer test-token")

	rec := httptest.NewRecorder()

	middleware.RequireAuth(&mockTokenValidator{})(http.HandlerFunc(h.DeleteBookmark)).
		ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("expected status 204, got %d", rec.Code)
	}
}

func TestBookmarkHandler_AddTagToBookmark(t *testing.T) {
	mock := &mockBookmarkService{
		addTag: func(ctx context.Context, userID, bookmarkID int64, tagName string) error {
			if userID != 1 || bookmarkID != 10 || tagName != "backend" {
				t.Errorf("unexpected arguments: %d %d %q",
					userID, bookmarkID, tagName)
			}

			return nil
		},
	}

	h := NewBookmarkHandlerWithService(mock)

	req := httptest.NewRequest(
		http.MethodPost,
		"/bookmarks/10/tags",
		strings.NewReader(`{"name":"backend"}`),
	)
	req.SetPathValue("id", "10")
	req.Header.Set("Authorization", "Bearer test-token")

	rec := httptest.NewRecorder()

	middleware.RequireAuth(&mockTokenValidator{})(http.HandlerFunc(h.AddTagToBookmark)).
		ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("expected status 204, got %d; body: %s",
			rec.Code, rec.Body.String())
	}
}
