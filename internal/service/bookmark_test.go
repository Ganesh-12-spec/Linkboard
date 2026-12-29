package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Ganesh-12-spec/Linkboard/internal/repository"
)

type mockBookmarkRepository struct {
	created     repository.Bookmark
	createErr   error
	listed      []repository.Bookmark
	hasMore     bool
	listErr     error
	found       repository.Bookmark
	getErr      error
	updated     repository.Bookmark
	updateErr   error
	deleteErr   error
	lastUserID  int64
	lastID      int64
	lastTitle   string
	lastURL     string
	lastTag     string
	lastSearch  string
	lastLimit   int64
	lastOffset  int64
	createCalls int
	listCalls   int
	getCalls    int
	updateCalls int
	deleteCalls int
}

func (m *mockBookmarkRepository) CreateBookmark(
	ctx context.Context,
	userID int64,
	title, url string,
) (repository.Bookmark, error) {
	m.createCalls++
	m.lastUserID = userID
	m.lastTitle = title
	m.lastURL = url
	return m.created, m.createErr
}

func (m *mockBookmarkRepository) ListBookmarks(
	ctx context.Context,
	userID int64,
	tag, search string,
	limit, offset int64,
) ([]repository.Bookmark, bool, error) {
	m.listCalls++
	m.lastUserID = userID
	m.lastTag = tag
	m.lastSearch = search
	m.lastLimit = limit
	m.lastOffset = offset
	return m.listed, m.hasMore, m.listErr
}

func (m *mockBookmarkRepository) GetBookmark(
	ctx context.Context,
	id, userID int64,
) (repository.Bookmark, error) {
	m.getCalls++
	m.lastID = id
	m.lastUserID = userID
	return m.found, m.getErr
}

func (m *mockBookmarkRepository) UpdateBookmark(
	ctx context.Context,
	id, userID int64,
	title, url string,
) (repository.Bookmark, error) {
	m.updateCalls++
	m.lastID = id
	m.lastUserID = userID
	m.lastTitle = title
	m.lastURL = url
	return m.updated, m.updateErr
}

func (m *mockBookmarkRepository) DeleteBookmark(
	ctx context.Context,
	id, userID int64,
) error {
	m.deleteCalls++
	m.lastID = id
	m.lastUserID = userID
	return m.deleteErr
}

type mockTagRepository struct {
	created      repository.Tag
	createErr    error
	assignErr    error
	lastName     string
	lastBookmark int64
	lastTag      int64
	createCalls  int
	assignCalls  int
}

func (m *mockTagRepository) CreateTag(
	ctx context.Context,
	name string,
) (repository.Tag, error) {
	m.createCalls++
	m.lastName = name
	return m.created, m.createErr
}

func (m *mockTagRepository) AssignTag(
	ctx context.Context,
	bookmarkID, tagID int64,
) error {
	m.assignCalls++
	m.lastBookmark = bookmarkID
	m.lastTag = tagID
	return m.assignErr
}

func TestCreateBookmark(t *testing.T) {
	mockRepo := &mockBookmarkRepository{
		created: repository.Bookmark{
			ID:    10,
			Title: "Go documentation",
			URL:   "https://go.dev",
		},
	}

	svc := NewBookmarkService(mockRepo, &mockTagRepository{})

	bookmark, err := svc.CreateBookmark(
		context.Background(),
		5,
		"Go documentation",
		"https://go.dev",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if bookmark.ID != 10 || bookmark.Title != "Go documentation" {
		t.Errorf("unexpected bookmark: %+v", bookmark)
	}

	if mockRepo.lastUserID != 5 {
		t.Errorf("expected user ID 5, got %d", mockRepo.lastUserID)
	}
}

func TestCreateBookmarkReturnsRepositoryError(t *testing.T) {
	expectedErr := errors.New("create failed")
	mockRepo := &mockBookmarkRepository{createErr: expectedErr}

	svc := NewBookmarkService(mockRepo, &mockTagRepository{})

	_, err := svc.CreateBookmark(context.Background(), 5, "Title", "https://go.dev")
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
}

func TestListBookmarksTrimsFiltersAndMapsResults(t *testing.T) {
	mockRepo := &mockBookmarkRepository{
		listed: []repository.Bookmark{
			{ID: 1, Title: "Go", URL: "https://go.dev"},
			{ID: 2, Title: "Postgres", URL: "https://postgresql.org"},
		},
		hasMore: true,
	}

	svc := NewBookmarkService(mockRepo, &mockTagRepository{})

	bookmarks, hasMore, err := svc.ListBookmarks(
		context.Background(),
		5,
		"  backend  ",
		"  golang  ",
		10,
		20,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(bookmarks) != 2 {
		t.Fatalf("expected 2 bookmarks, got %d", len(bookmarks))
	}

	if !hasMore {
		t.Error("expected hasMore to be true")
	}

	if mockRepo.lastTag != "backend" || mockRepo.lastSearch != "golang" {
		t.Errorf("filters were not trimmed: tag=%q search=%q", mockRepo.lastTag, mockRepo.lastSearch)
	}

	if mockRepo.lastLimit != 10 || mockRepo.lastOffset != 20 {
		t.Errorf("unexpected pagination: limit=%d offset=%d", mockRepo.lastLimit, mockRepo.lastOffset)
	}

	if bookmarks[0].Title != "Go" {
		t.Errorf("unexpected mapped bookmark: %+v", bookmarks[0])
	}
}

func TestListBookmarksRejectsLongFilters(t *testing.T) {
	tests := []struct {
		name   string
		tag    string
		search string
	}{
		{
			name: "tag too long",
			tag:  strings.Repeat("a", 51),
		},
		{
			name:   "search too long",
			search: strings.Repeat("a", 201),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockBookmarkRepository{}
			svc := NewBookmarkService(mockRepo, &mockTagRepository{})

			_, _, err := svc.ListBookmarks(
				context.Background(),
				5,
				tt.tag,
				tt.search,
				10,
				0,
			)

			if err == nil {
				t.Fatal("expected validation error")
			}

			if mockRepo.listCalls != 0 {
				t.Fatal("repository should not be called for invalid filters")
			}
		})
	}
}

func TestListBookmarksReturnsRepositoryError(t *testing.T) {
	expectedErr := errors.New("list failed")
	mockRepo := &mockBookmarkRepository{listErr: expectedErr}

	svc := NewBookmarkService(mockRepo, &mockTagRepository{})

	_, _, err := svc.ListBookmarks(context.Background(), 5, "", "", 10, 0)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
}

func TestGetBookmark(t *testing.T) {
	mockRepo := &mockBookmarkRepository{
		found: repository.Bookmark{
			ID:    10,
			Title: "Go",
			URL:   "https://go.dev",
		},
	}

	svc := NewBookmarkService(mockRepo, &mockTagRepository{})

	bookmark, err := svc.GetBookmark(context.Background(), 5, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if bookmark.ID != 10 {
		t.Errorf("expected ID 10, got %d", bookmark.ID)
	}

	if mockRepo.lastID != 10 || mockRepo.lastUserID != 5 {
		t.Errorf("incorrect repository arguments: ID=%d userID=%d", mockRepo.lastID, mockRepo.lastUserID)
	}
}

func TestUpdateBookmark(t *testing.T) {
	mockRepo := &mockBookmarkRepository{
		updated: repository.Bookmark{
			ID:    10,
			Title: "Updated",
			URL:   "https://go.dev",
		},
	}

	svc := NewBookmarkService(mockRepo, &mockTagRepository{})

	bookmark, err := svc.UpdateBookmark(
		context.Background(),
		5,
		10,
		"Updated",
		"https://go.dev",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if bookmark.Title != "Updated" {
		t.Errorf("expected updated title, got %q", bookmark.Title)
	}

	if mockRepo.lastID != 10 || mockRepo.lastUserID != 5 {
		t.Error("incorrect ownership arguments passed to repository")
	}
}

func TestDeleteBookmark(t *testing.T) {
	mockRepo := &mockBookmarkRepository{}
	svc := NewBookmarkService(mockRepo, &mockTagRepository{})

	err := svc.DeleteBookmark(context.Background(), 5, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mockRepo.lastID != 10 || mockRepo.lastUserID != 5 {
		t.Error("incorrect ownership arguments passed to repository")
	}
}

func TestAddTagToBookmark(t *testing.T) {
	mockRepo := &mockBookmarkRepository{
		found: repository.Bookmark{ID: 10},
	}
	mockTags := &mockTagRepository{
		created: repository.Tag{ID: 7, Name: "backend"},
	}

	svc := NewBookmarkService(mockRepo, mockTags)

	err := svc.AddTagToBookmark(context.Background(), 5, 10, "  backend  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mockRepo.getCalls != 1 {
		t.Fatal("expected ownership check")
	}

	if mockTags.lastName != "backend" {
		t.Errorf("expected trimmed tag name, got %q", mockTags.lastName)
	}

	if mockTags.lastBookmark != 10 || mockTags.lastTag != 7 {
		t.Errorf("incorrect tag assignment: bookmark=%d tag=%d", mockTags.lastBookmark, mockTags.lastTag)
	}
}

func TestAddTagToBookmarkRejectsInvalidName(t *testing.T) {
	tests := []struct {
		name string
		tag  string
	}{
		{name: "empty", tag: "   "},
		{name: "too long", tag: strings.Repeat("a", 51)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockBookmarkRepository{}
			mockTags := &mockTagRepository{}
			svc := NewBookmarkService(mockRepo, mockTags)

			err := svc.AddTagToBookmark(context.Background(), 5, 10, tt.tag)
			if err == nil {
				t.Fatal("expected validation error")
			}

			if mockRepo.getCalls != 0 || mockTags.createCalls != 0 {
				t.Fatal("repositories should not be called for invalid tag names")
			}
		})
	}
}

func TestAddTagToBookmarkChecksOwnershipBeforeCreatingTag(t *testing.T) {
	expectedErr := errors.New("bookmark not found")
	mockRepo := &mockBookmarkRepository{getErr: expectedErr}
	mockTags := &mockTagRepository{}

	svc := NewBookmarkService(mockRepo, mockTags)

	err := svc.AddTagToBookmark(context.Background(), 5, 10, "backend")
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected ownership error, got %v", err)
	}

	if mockTags.createCalls != 0 || mockTags.assignCalls != 0 {
		t.Fatal("tag operations should not run when ownership check fails")
	}
}

func TestAddTagToBookmarkReturnsAssignmentError(t *testing.T) {
	expectedErr := errors.New("assignment failed")
	mockRepo := &mockBookmarkRepository{
		found: repository.Bookmark{ID: 10},
	}
	mockTags := &mockTagRepository{
		created:   repository.Tag{ID: 7, Name: "backend"},
		assignErr: expectedErr,
	}

	svc := NewBookmarkService(mockRepo, mockTags)

	err := svc.AddTagToBookmark(context.Background(), 5, 10, "backend")
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected assignment error, got %v", err)
	}
}
