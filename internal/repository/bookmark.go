package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type BookmarkRepository struct {
	db *pgxpool.Pool
}

type Bookmark struct {
	ID    int64
	Title string
	URL   string
}

func NewBookmarkRepository(db *pgxpool.Pool) BookmarkRepository {
	return BookmarkRepository{db: db}
}

// Create bookmark for a specific user.
func (r BookmarkRepository) CreateBookmark(
	ctx context.Context,
	userID int64,
	title string,
	url string,
) (Bookmark, error) {
	var bookmark Bookmark

	err := r.db.QueryRow(
		ctx,
		`INSERT INTO bookmarks (user_id, title, url)
		 VALUES ($1, $2, $3)
		 RETURNING id, title, url`,
		userID,
		title,
		url,
	).Scan(
		&bookmark.ID,
		&bookmark.Title,
		&bookmark.URL,
	)

	if err != nil {
		return Bookmark{}, err
	}

	return bookmark, nil
}

// List only bookmarks belonging to a specific user.
func (r BookmarkRepository) ListBookmarks(
	ctx context.Context,
	userID int64,
	limit, offset int64,
) ([]Bookmark, error) {
	rows, err := r.db.Query(
		ctx,
		`SELECT id, title, url
		 FROM bookmarks
		 WHERE user_id = $1
		 AND deleted_at IS NULL
		 ORDER BY created_at DESC, id DESC
		 LIMIT $2 OFFSET $3`,
		userID,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bookmarks := make([]Bookmark, 0)

	for rows.Next() {
		var bookmark Bookmark

		if err := rows.Scan(
			&bookmark.ID,
			&bookmark.Title,
			&bookmark.URL,
		); err != nil {
			return nil, err
		}

		bookmarks = append(bookmarks, bookmark)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bookmarks, nil
}

// Get a bookmark only if it belongs to the requesting user.
func (r BookmarkRepository) GetBookmark(
	ctx context.Context,
	id int64,
	userID int64,
) (Bookmark, error) {
	var bookmark Bookmark

	err := r.db.QueryRow(
		ctx,
		`SELECT id, title, url
		 FROM bookmarks
		 WHERE id = $1
		 AND user_id = $2
		 AND deleted_at IS NULL`,
		id,
		userID,
	).Scan(
		&bookmark.ID,
		&bookmark.Title,
		&bookmark.URL,
	)

	if err != nil {
		return Bookmark{}, err
	}

	return bookmark, nil
}

// Update only a bookmark owned by the requesting user.
func (r BookmarkRepository) UpdateBookmark(
	ctx context.Context,
	id int64,
	userID int64,
	title string,
	url string,
) (Bookmark, error) {
	var bookmark Bookmark

	err := r.db.QueryRow(
		ctx,
		`UPDATE bookmarks
		 SET title = $1,
		     url = $2,
		     updated_at = now()
		 WHERE id = $3
		 AND user_id = $4
		 AND deleted_at IS NULL
		 RETURNING id, title, url`,
		title,
		url,
		id,
		userID,
	).Scan(
		&bookmark.ID,
		&bookmark.Title,
		&bookmark.URL,
	)

	if err != nil {
		return Bookmark{}, err
	}

	return bookmark, nil
}

// Soft-delete only a bookmark owned by the requesting user.
func (r BookmarkRepository) DeleteBookmark(
	ctx context.Context,
	id int64,
	userID int64,
) error {
	var deletedID int64

	err := r.db.QueryRow(
		ctx,
		`UPDATE bookmarks
		 SET deleted_at = now()
		 WHERE id = $1
		 AND user_id = $2
		 AND deleted_at IS NULL
		 RETURNING id`,
		id,
		userID,
	).Scan(&deletedID)

	if err != nil {
		return err
	}

	return nil
}
