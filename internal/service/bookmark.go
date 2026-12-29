package service

import (
	"context"
	"errors"
	"strings"

	"github.com/Ganesh-12-spec/Linkboard/internal/repository"
)

type bookmarkRepository interface {
	CreateBookmark(ctx context.Context, userID int64, title, url string) (repository.Bookmark, error)
	ListBookmarks(ctx context.Context, userID int64, tag, search string, limit, offset int64) ([]repository.Bookmark, bool, error)
	GetBookmark(ctx context.Context, id, userID int64) (repository.Bookmark, error)
	UpdateBookmark(ctx context.Context, id, userID int64, title, url string) (repository.Bookmark, error)
	DeleteBookmark(ctx context.Context, id, userID int64) error
}

type tagRepository interface {
	CreateTag(ctx context.Context, name string) (repository.Tag, error)
	AssignTag(ctx context.Context, bookmarkID, tagID int64) error
}

type Bookmark struct {
	ID    int64
	Title string
	URL   string
}

type BookmarkService struct {
	repo    bookmarkRepository
	tagRepo tagRepository
}

func NewBookmarkService(
	repo bookmarkRepository,
	tagRepo tagRepository,
) BookmarkService {
	return BookmarkService{
		repo:    repo,
		tagRepo: tagRepo,
	}
}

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

func (s BookmarkService) DeleteBookmark(
	ctx context.Context,
	userID int64,
	id int64,
) error {
	return s.repo.DeleteBookmark(ctx, id, userID)
}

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

	_, err := s.repo.GetBookmark(ctx, bookmarkID, userID)
	if err != nil {
		return err
	}

	tag, err := s.tagRepo.CreateTag(ctx, tagName)
	if err != nil {
		return err
	}

	return s.tagRepo.AssignTag(ctx, bookmarkID, tag.ID)
}
