package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v5"
	"github.com/stretchr/testify/require"
)

func TestCreateTag(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewTagRepository(mock)

	expected := Tag{ID: 1, Name: "backend"}

	mock.ExpectQuery("INSERT INTO tags").
		WithArgs("backend").
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "name"}).
				AddRow(expected.ID, expected.Name),
		)

	actual, err := repo.CreateTag(context.Background(), "backend")

	require.NoError(t, err)
	require.Equal(t, expected, actual)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateTagDatabaseError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewTagRepository(mock)

	mock.ExpectQuery("INSERT INTO tags").
		WithArgs("backend").
		WillReturnError(errors.New("database unavailable"))

	actual, err := repo.CreateTag(context.Background(), "backend")

	require.Error(t, err)
	require.Equal(t, Tag{}, actual)
	require.EqualError(t, err, "database unavailable")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAssignTag(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewTagRepository(mock)

	mock.ExpectExec("INSERT INTO bookmark_tags").
		WithArgs(int64(10), int64(2)).
		WillReturnResult(pgconn.NewCommandTag("INSERT 0 1"))

	err = repo.AssignTag(context.Background(), 10, 2)

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAssignTagDatabaseError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewTagRepository(mock)

	mock.ExpectExec("INSERT INTO bookmark_tags").
		WithArgs(int64(10), int64(2)).
		WillReturnError(errors.New("database unavailable"))

	err = repo.AssignTag(context.Background(), 10, 2)

	require.EqualError(t, err, "database unavailable")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetTagByName(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewTagRepository(mock)

	expected := Tag{ID: 2, Name: "Backend"}

	mock.ExpectQuery("SELECT id, name").
		WithArgs("backend").
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "name"}).
				AddRow(expected.ID, expected.Name),
		)

	actual, err := repo.GetTagByName(context.Background(), "backend")

	require.NoError(t, err)
	require.Equal(t, expected, actual)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetTagByNameNotFound(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewTagRepository(mock)

	mock.ExpectQuery("SELECT id, name").
		WithArgs("missing").
		WillReturnError(errors.New("tag not found"))

	actual, err := repo.GetTagByName(context.Background(), "missing")

	require.Error(t, err)
	require.Equal(t, Tag{}, actual)
	require.EqualError(t, err, "tag not found")
	require.NoError(t, mock.ExpectationsWereMet())
}
