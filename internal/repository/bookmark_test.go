package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/pashagolub/pgxmock/v5"
	"github.com/stretchr/testify/require"
)

func TestCreateBookmark(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewBookmarkRepository(mock)

	expected := Bookmark{
		ID:    1,
		Title: "Go Documentation",
		URL:   "https://go.dev",
	}

	mock.ExpectQuery("INSERT INTO bookmarks").
		WithArgs(int64(10), "Go Documentation", "https://go.dev").
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "title", "url"}).
				AddRow(expected.ID, expected.Title, expected.URL),
		)

	actual, err := repo.CreateBookmark(
		context.Background(),
		10,
		"Go Documentation",
		"https://go.dev",
	)

	require.NoError(t, err)
	require.Equal(t, expected, actual)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateBookmarkDatabaseError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewBookmarkRepository(mock)

	mock.ExpectQuery("INSERT INTO bookmarks").
		WithArgs(int64(10), "Go Documentation", "https://go.dev").
		WillReturnError(errors.New("database unavailable"))

	actual, err := repo.CreateBookmark(
		context.Background(),
		10,
		"Go Documentation",
		"https://go.dev",
	)

	require.Error(t, err)
	require.Equal(t, Bookmark{}, actual)
	require.EqualError(t, err, "database unavailable")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestListBookmarks(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewBookmarkRepository(mock)

	expected := []Bookmark{
		{ID: 1, Title: "Go Docs", URL: "https://go.dev"},
		{ID: 2, Title: "PostgreSQL", URL: "https://postgresql.org"},
	}

	mock.ExpectQuery("SELECT b.id, b.title, b.url").
		WithArgs(int64(10), "", "", int64(3), int64(0)).
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "title", "url"}).
				AddRow(expected[0].ID, expected[0].Title, expected[0].URL).
				AddRow(expected[1].ID, expected[1].Title, expected[1].URL),
		)

	actual, hasMore, err := repo.ListBookmarks(
		context.Background(),
		10,
		"",
		"",
		2,
		0,
	)

	require.NoError(t, err)
	require.Equal(t, expected, actual)
	require.False(t, hasMore)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestListBookmarksHasMore(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewBookmarkRepository(mock)

	mock.ExpectQuery("SELECT b.id, b.title, b.url").
		WithArgs(int64(10), "", "", int64(3), int64(0)).
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "title", "url"}).
				AddRow(int64(1), "Go Docs", "https://go.dev").
				AddRow(int64(2), "PostgreSQL", "https://postgresql.org").
				AddRow(int64(3), "Redis", "https://redis.io"),
		)

	actual, hasMore, err := repo.ListBookmarks(
		context.Background(),
		10,
		"",
		"",
		2,
		0,
	)

	require.NoError(t, err)
	require.Len(t, actual, 2)
	require.True(t, hasMore)
	require.Equal(t, int64(1), actual[0].ID)
	require.Equal(t, int64(2), actual[1].ID)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestListBookmarksDatabaseError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewBookmarkRepository(mock)

	mock.ExpectQuery("SELECT b.id, b.title, b.url").
		WithArgs(int64(10), "", "", int64(3), int64(0)).
		WillReturnError(errors.New("database unavailable"))

	actual, hasMore, err := repo.ListBookmarks(
		context.Background(),
		10,
		"",
		"",
		2,
		0,
	)

	require.Error(t, err)
	require.Nil(t, actual)
	require.False(t, hasMore)
	require.EqualError(t, err, "database unavailable")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetBookmark(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewBookmarkRepository(mock)

	expected := Bookmark{
		ID:    5,
		Title: "Go Documentation",
		URL:   "https://go.dev",
	}

	mock.ExpectQuery("SELECT id, title, url").
		WithArgs(int64(5), int64(10)).
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "title", "url"}).
				AddRow(expected.ID, expected.Title, expected.URL),
		)

	actual, err := repo.GetBookmark(context.Background(), 5, 10)

	require.NoError(t, err)
	require.Equal(t, expected, actual)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetBookmarkNotFound(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewBookmarkRepository(mock)

	mock.ExpectQuery("SELECT id, title, url").
		WithArgs(int64(5), int64(10)).
		WillReturnError(errors.New("bookmark not found"))

	actual, err := repo.GetBookmark(context.Background(), 5, 10)

	require.Error(t, err)
	require.Equal(t, Bookmark{}, actual)
	require.EqualError(t, err, "bookmark not found")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateBookmark(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewBookmarkRepository(mock)

	expected := Bookmark{
		ID:    5,
		Title: "Updated Go Docs",
		URL:   "https://go.dev/doc",
	}

	mock.ExpectQuery("UPDATE bookmarks").
		WithArgs("Updated Go Docs", "https://go.dev/doc", int64(5), int64(10)).
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "title", "url"}).
				AddRow(expected.ID, expected.Title, expected.URL),
		)

	actual, err := repo.UpdateBookmark(
		context.Background(),
		5,
		10,
		"Updated Go Docs",
		"https://go.dev/doc",
	)

	require.NoError(t, err)
	require.Equal(t, expected, actual)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateBookmarkDatabaseError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewBookmarkRepository(mock)

	mock.ExpectQuery("UPDATE bookmarks").
		WithArgs("Updated Go Docs", "https://go.dev/doc", int64(5), int64(10)).
		WillReturnError(errors.New("database unavailable"))

	actual, err := repo.UpdateBookmark(
		context.Background(),
		5,
		10,
		"Updated Go Docs",
		"https://go.dev/doc",
	)

	require.Error(t, err)
	require.Equal(t, Bookmark{}, actual)
	require.EqualError(t, err, "database unavailable")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteBookmark(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewBookmarkRepository(mock)

	mock.ExpectQuery("UPDATE bookmarks").
		WithArgs(int64(5), int64(10)).
		WillReturnRows(
			pgxmock.NewRows([]string{"id"}).AddRow(int64(5)),
		)

	err = repo.DeleteBookmark(context.Background(), 5, 10)

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteBookmarkDatabaseError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewBookmarkRepository(mock)

	mock.ExpectQuery("UPDATE bookmarks").
		WithArgs(int64(5), int64(10)).
		WillReturnError(errors.New("database unavailable"))

	err = repo.DeleteBookmark(context.Background(), 5, 10)

	require.EqualError(t, err, "database unavailable")
	require.NoError(t, mock.ExpectationsWereMet())
}
