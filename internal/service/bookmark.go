package service

import (
	"context"
	"errors"
	"strings"

	"github.com/Ganesh-12-spec/Linkboard/internal/repository"
)

type Bookmark struct {
	ID    int64
	Title string
	URL   string
}

type BookmarkService struct {
	repo    repository.BookmarkRepository
	tagRepo repository.TagRepository
}

func NewBookmarkService(
	repo repository.BookmarkRepository,
	tagRepo repository.TagRepository,
) BookmarkService {
	return BookmarkService{
		repo:    repo,
		tagRepo: tagRepo,
	}
}

// Create bookmark for a specific user.
func (s BookmarkService) CreateBookmark(
	ctx context.Context,
	userID int64,
	title string,
	url string,
) (Bookmark, error) {
	bookmark, err := s.repo.CreateBookmark(ctx, userID, title, url)
	if err != nil {
		return Bookmark{}, err
	}

	return Bookmark{
		ID:    bookmark.ID,
		Title: bookmark.Title,
		URL:   bookmark.URL,
	}, nil
}

// List bookmarks belonging to a specific user,
// optionally filtered by tag and search, with pagination.
func (s BookmarkService) ListBookmarks(
	ctx context.Context,
	userID int64,
	tag string,
	search string,
	limit, offset int64,
) ([]Bookmark, bool, error) {
	tag = strings.TrimSpace(tag)
	search = strings.TrimSpace(search)

	if len(tag) > 50 {
		return nil, false, errors.New("tag name must be 50 characters or fewer")
	}

	if len(search) > 200 {
		return nil, false, errors.New("search query must be 200 characters or fewer")
	}

	bookmarks, hasMore, err := s.repo.ListBookmarks(
		ctx,
		userID,
		tag,
		search,
		limit,
		offset,
	)
	if err != nil {
		return nil, false, err
	}

	result := make([]Bookmark, 0, len(bookmarks))

	for _, bookmark := range bookmarks {
		result = append(result, Bookmark{
			ID:    bookmark.ID,
			Title: bookmark.Title,
			URL:   bookmark.URL,
		})
	}

	return result, hasMore, nil
}

// Get a bookmark belonging to a specific user.
func (s BookmarkService) GetBookmark(
	ctx context.Context,
	userID int64,
	id int64,
) (Bookmark, error) {
	bookmark, err := s.repo.GetBookmark(ctx, id, userID)
	if err != nil {
		return Bookmark{}, err
	}

	return Bookmark{
		ID:    bookmark.ID,
		Title: bookmark.Title,
		URL:   bookmark.URL,
	}, nil
}

// Update a bookmark belonging to a specific user.
func (s BookmarkService) UpdateBookmark(
	ctx context.Context,
	userID int64,
	id int64,
	title string,
	url string,
) (Bookmark, error) {
	bookmark, err := s.repo.UpdateBookmark(
		ctx,
		id,
		userID,
		title,
		url,
	)
	if err != nil {
		return Bookmark{}, err
	}

	return Bookmark{
		ID:    bookmark.ID,
		Title: bookmark.Title,
		URL:   bookmark.URL,
	}, nil
}

// Delete a bookmark belonging to a specific user.
func (s BookmarkService) DeleteBookmark(
	ctx context.Context,
	userID int64,
	id int64,
) error {
	return s.repo.DeleteBookmark(ctx, id, userID)
}

// Add a tag to a bookmark owned by the authenticated user.
func (s BookmarkService) AddTagToBookmark(
	ctx context.Context,
	userID int64,
	bookmarkID int64,
	tagName string,
) error {
	tagName = strings.TrimSpace(tagName)

	if tagName == "" || len(tagName) > 50 {
		return errors.New("tag name must contain 1 to 50 characters")
	}

	// Verify bookmark ownership.
	_, err := s.repo.GetBookmark(ctx, bookmarkID, userID)
	if err != nil {
		return err
	}

	// Create the tag or reuse an existing tag.
	tag, err := s.tagRepo.CreateTag(ctx, tagName)
	if err != nil {
		return err
	}

	// Associate the tag with the bookmark.
	return s.tagRepo.AssignTag(ctx, bookmarkID, tag.ID)
}
