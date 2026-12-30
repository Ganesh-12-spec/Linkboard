package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v5"
	"github.com/stretchr/testify/require"
)

func TestCreateUser(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewUserRepository(mock)

	now := time.Now()
	expected := User{
		ID:        1,
		Name:      "Ganesh",
		Email:     "ganesh@example.com",
		CreatedAt: now,
	}

	mock.ExpectQuery("INSERT INTO users").
		WithArgs("Ganesh", "ganesh@example.com", "hashed-password").
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "name", "email", "created_at"}).
				AddRow(expected.ID, expected.Name, expected.Email, expected.CreatedAt),
		)

	actual, err := repo.CreateUser(
		context.Background(),
		"Ganesh",
		"ganesh@example.com",
		"hashed-password",
	)

	require.NoError(t, err)
	require.Equal(t, expected, actual)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateUserDatabaseError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewUserRepository(mock)

	mock.ExpectQuery("INSERT INTO users").
		WithArgs("Ganesh", "ganesh@example.com", "hashed-password").
		WillReturnError(errors.New("database unavailable"))

	actual, err := repo.CreateUser(
		context.Background(),
		"Ganesh",
		"ganesh@example.com",
		"hashed-password",
	)

	require.Error(t, err)
	require.Equal(t, User{}, actual)
	require.EqualError(t, err, "database unavailable")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUserByEmail(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewUserRepository(mock)

	now := time.Now()
	expected := User{
		ID:           1,
		Name:         "Ganesh",
		Email:        "ganesh@example.com",
		PasswordHash: "hashed-password",
		CreatedAt:    now,
	}

	mock.ExpectQuery("SELECT id, name, email, password_hash, created_at").
		WithArgs("ganesh@example.com").
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "name", "email", "password_hash", "created_at"}).
				AddRow(
					expected.ID,
					expected.Name,
					expected.Email,
					expected.PasswordHash,
					expected.CreatedAt,
				),
		)

	actual, err := repo.GetUserByEmail(
		context.Background(),
		"ganesh@example.com",
	)

	require.NoError(t, err)
	require.Equal(t, expected, actual)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUserByEmailNotFound(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	repo := NewUserRepository(mock)

	mock.ExpectQuery("SELECT id, name, email, password_hash, created_at").
		WithArgs("missing@example.com").
		WillReturnError(errors.New("user not found"))

	actual, err := repo.GetUserByEmail(
		context.Background(),
		"missing@example.com",
	)

	require.Error(t, err)
	require.Equal(t, User{}, actual)
	require.EqualError(t, err, "user not found")
	require.NoError(t, mock.ExpectationsWereMet())
}
