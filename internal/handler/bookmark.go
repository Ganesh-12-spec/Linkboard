package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/Ganesh-12-spec/Linkboard/internal/middleware"
	"github.com/Ganesh-12-spec/Linkboard/internal/repository"
	"github.com/Ganesh-12-spec/Linkboard/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookmarkResponse struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

type CreateBookmarkRequest struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type AddTagRequest struct {
	Name string `json:"name"`
}

type PaginationResponse struct {
	Limit   int64 `json:"limit"`
	Offset  int64 `json:"offset"`
	HasMore bool  `json:"has_more"`
}

type ListBookmarksResponse struct {
	Data       []BookmarkResponse `json:"data"`
	Pagination PaginationResponse `json:"pagination"`
}

// bookmarkServiceInterface defines what the handler needs from the service.
type bookmarkServiceInterface interface {
	ListBookmarks(
		ctx context.Context,
		userID int64,
		tag, search string,
		limit, offset int64,
	) ([]service.Bookmark, bool, error)

	CreateBookmark(
		ctx context.Context,
		userID int64,
		title, url string,
	) (service.Bookmark, error)

	GetBookmark(
		ctx context.Context,
		userID, id int64,
	) (service.Bookmark, error)

	UpdateBookmark(
		ctx context.Context,
		userID, id int64,
		title, url string,
	) (service.Bookmark, error)

	DeleteBookmark(
		ctx context.Context,
		userID, id int64,
	) error

	AddTagToBookmark(
		ctx context.Context,
		userID, bookmarkID int64,
		tagName string,
	) error
}

type BookmarkHandler struct {
	service bookmarkServiceInterface
}

// NewBookmarkHandler creates the production service using PostgreSQL.
func NewBookmarkHandler(db *pgxpool.Pool) *BookmarkHandler {
	bookmarkRepo := repository.NewBookmarkRepository(db)
	tagRepo := repository.NewTagRepository(db)

	bookmarkSvc := service.NewBookmarkService(
		bookmarkRepo,
		tagRepo,
	)

	return NewBookmarkHandlerWithService(bookmarkSvc)
}

// NewBookmarkHandlerWithService allows tests to inject a mock service.
func NewBookmarkHandlerWithService(s bookmarkServiceInterface) *BookmarkHandler {
	return &BookmarkHandler{
		service: s,
	}
}

// requestUserID retrieves the authenticated user ID from request context.
func requestUserID(r *http.Request) (int64, bool) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	return userID, ok && userID > 0
}

// List bookmarks belonging to the authenticated user,
// optionally filtered by tag and search, with pagination.
func (h *BookmarkHandler) ListBookmarks(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := requestUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	tag := strings.TrimSpace(r.URL.Query().Get("tag"))
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	if len(tag) > 50 {
		http.Error(w, "tag must be 50 characters or fewer", http.StatusBadRequest)
		return
	}

	if len(search) > 200 {
		http.Error(w, "search query must be 200 characters or fewer", http.StatusBadRequest)
		return
	}

	limit := int64(10)
	offset := int64(0)

	if limitStr != "" {
		parsedLimit, err := strconv.ParseInt(limitStr, 10, 64)

		if err != nil || parsedLimit < 1 || parsedLimit > 100 {
			http.Error(w, "limit must be between 1 and 100", http.StatusBadRequest)
			return
		}

		limit = parsedLimit
	}

	if offsetStr != "" {
		parsedOffset, err := strconv.ParseInt(offsetStr, 10, 64)

		if err != nil || parsedOffset < 0 {
			http.Error(w, "offset must be zero or greater", http.StatusBadRequest)
			return
		}

		offset = parsedOffset
	}

	bookmarks, hasMore, err := h.service.ListBookmarks(
		r.Context(),
		userID,
		tag,
		search,
		limit,
		offset,
	)
	if err != nil {
		http.Error(w, "failed to get bookmarks", http.StatusInternalServerError)
		return
	}

	data := make([]BookmarkResponse, 0, len(bookmarks))

	for _, bookmark := range bookmarks {
		data = append(data, BookmarkResponse{
			ID:    bookmark.ID,
			Title: bookmark.Title,
			URL:   bookmark.URL,
		})
	}

	response := ListBookmarksResponse{
		Data: data,
		Pagination: PaginationResponse{
			Limit:   limit,
			Offset:  offset,
			HasMore: hasMore,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(response)
}

// Create a bookmark for the authenticated user.
func (h *BookmarkHandler) CreateBookmark(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := requestUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req CreateBookmarkRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.URL = strings.TrimSpace(req.URL)

	if req.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	if len(req.Title) > 255 {
		http.Error(w, "title must be 255 characters or fewer", http.StatusBadRequest)
		return
	}

	parsedURL, err := url.ParseRequestURI(req.URL)
	if err != nil ||
		parsedURL.Host == "" ||
		(parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		http.Error(w, "invalid HTTP or HTTPS URL", http.StatusBadRequest)
		return
	}

	bookmark, err := h.service.CreateBookmark(
		r.Context(),
		userID,
		req.Title,
		req.URL,
	)
	if err != nil {
		http.Error(w, "failed to create bookmark", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(BookmarkResponse{
		ID:    bookmark.ID,
		Title: bookmark.Title,
		URL:   bookmark.URL,
	})
}

// Get a bookmark only if it belongs to the authenticated user.
func (h *BookmarkHandler) GetBookmark(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := requestUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid bookmark ID", http.StatusBadRequest)
		return
	}

	bookmark, err := h.service.GetBookmark(r.Context(), userID, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Bookmark not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(BookmarkResponse{
		ID:    bookmark.ID,
		Title: bookmark.Title,
		URL:   bookmark.URL,
	})
}

// Update a bookmark only if it belongs to the authenticated user.
func (h *BookmarkHandler) UpdateBookmark(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := requestUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid bookmark ID", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req CreateBookmarkRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.URL = strings.TrimSpace(req.URL)

	if req.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	if len(req.Title) > 255 {
		http.Error(w, "title must be 255 characters or fewer", http.StatusBadRequest)
		return
	}

	parsedURL, err := url.ParseRequestURI(req.URL)
	if err != nil ||
		parsedURL.Host == "" ||
		(parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		http.Error(w, "invalid HTTP or HTTPS URL", http.StatusBadRequest)
		return
	}

	bookmark, err := h.service.UpdateBookmark(
		r.Context(),
		userID,
		id,
		req.Title,
		req.URL,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Bookmark not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(BookmarkResponse{
		ID:    bookmark.ID,
		Title: bookmark.Title,
		URL:   bookmark.URL,
	})
}

// Delete a bookmark only if it belongs to the authenticated user.
func (h *BookmarkHandler) DeleteBookmark(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := requestUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid bookmark ID", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteBookmark(r.Context(), userID, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Bookmark not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Add a tag to a bookmark owned by the authenticated user.
func (h *BookmarkHandler) AddTagToBookmark(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := requestUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid bookmark ID", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req AddTagRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	req.Name = strings.TrimSpace(req.Name)

	if req.Name == "" || len(req.Name) > 50 {
		http.Error(w, "tag name must contain 1 to 50 characters", http.StatusBadRequest)
		return
	}

	err = h.service.AddTagToBookmark(
		r.Context(),
		userID,
		id,
		req.Name,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Bookmark not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
