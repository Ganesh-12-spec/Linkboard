package service

import (
	"context"

	"github.com/Ganesh-12-spec/Linkboard/internal/repository"
)

type Bookmark struct {
	ID    int64
	Title string
	URL   string
}

type BookmarkService struct {
	repo repository.BookmarkRepository
	tagRepo repository.TagRepository
}

func NewBookmarkService(
	repo repository.BookmarkRepository,
	tagRepo repository.TagRepository,
) BookmarkService {
	return BookmarkService{repo: repo, tagRepo: tagRepo}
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

// List bookmarks belonging to a specific user.
func (s BookmarkService) ListBookmarks(
	ctx context.Context,
	userID int64,
	limit, offset int64,
) ([]Bookmark, error) {
	bookmarks, err := s.repo.ListBookmarks(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}

	result := make([]Bookmark, 0, len(bookmarks))

	for _, bookmark := range bookmarks {
		result = append(result, Bookmark{
			ID:    bookmark.ID,
			Title: bookmark.Title,
			URL:   bookmark.URL,
		})
	}

	return result, nil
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
