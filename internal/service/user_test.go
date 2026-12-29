package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Ganesh-12-spec/Linkboard/internal/repository"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type mockUserRepository struct {
	user       repository.User
	createErr  error
	getErr     error
	savedHash  string
	savedName  string
	savedEmail string
}

func (m *mockUserRepository) CreateUser(
	ctx context.Context,
	name, email, passwordHash string,
) (repository.User, error) {
	m.savedName = name
	m.savedEmail = email
	m.savedHash = passwordHash

	if m.createErr != nil {
		return repository.User{}, m.createErr
	}

	return m.user, nil
}

func (m *mockUserRepository) GetUserByEmail(
	ctx context.Context,
	email string,
) (repository.User, error) {
	if m.getErr != nil {
		return repository.User{}, m.getErr
	}

	return m.user, nil
}

func TestCreateUserHashesPassword(t *testing.T) {
	mockRepo := &mockUserRepository{
		user: repository.User{
			ID:    1,
			Name:  "Ganesh",
			Email: "ganesh@example.com",
		},
	}

	svc := NewUserService(mockRepo)

	user, err := svc.CreateUser(
		context.Background(),
		"Ganesh",
		"ganesh@example.com",
		"secret123",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.ID != 1 {
		t.Errorf("expected user ID 1, got %d", user.ID)
	}

	if mockRepo.savedName != "Ganesh" {
		t.Errorf("unexpected saved name: %s", mockRepo.savedName)
	}

	if mockRepo.savedEmail != "ganesh@example.com" {
		t.Errorf("unexpected saved email: %s", mockRepo.savedEmail)
	}

	if mockRepo.savedHash == "secret123" || mockRepo.savedHash == "" {
		t.Fatal("password was not hashed before saving")
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(mockRepo.savedHash),
		[]byte("secret123"),
	); err != nil {
		t.Fatalf("saved password hash does not match original password: %v", err)
	}
}

func TestCreateUserReturnsRepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	mockRepo := &mockUserRepository{
		createErr: expectedErr,
	}

	svc := NewUserService(mockRepo)

	_, err := svc.CreateUser(
		context.Background(),
		"Ganesh",
		"ganesh@example.com",
		"secret123",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
}

func TestLoginSuccess(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte("secret123"),
		bcrypt.DefaultCost,
	)
	if err != nil {
		t.Fatal(err)
	}

	expectedUser := repository.User{
		ID:           1,
		Name:         "Ganesh",
		Email:        "ganesh@example.com",
		PasswordHash: string(hash),
	}

	mockRepo := &mockUserRepository{user: expectedUser}
	svc := NewUserService(mockRepo)

	user, err := svc.Login(
		context.Background(),
		"ganesh@example.com",
		"secret123",
	)
	if err != nil {
		t.Fatalf("unexpected login error: %v", err)
	}

	if user.ID != expectedUser.ID {
		t.Errorf("expected user ID %d, got %d", expectedUser.ID, user.ID)
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte("secret123"),
		bcrypt.DefaultCost,
	)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		getErr error
		pass   string
	}{
		{
			name:   "unknown email",
			getErr: pgx.ErrNoRows,
			pass:   "secret123",
		},
		{
			name: "wrong password",
			pass: "wrong-password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockUserRepository{
				user: repository.User{
					ID:           1,
					Email:        "ganesh@example.com",
					PasswordHash: string(hash),
				},
				getErr: tt.getErr,
			}

			svc := NewUserService(mockRepo)

			_, err := svc.Login(
				context.Background(),
				"ganesh@example.com",
				tt.pass,
			)

			if !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("expected ErrInvalidCredentials, got %v", err)
			}
		})
	}
}

func TestLoginReturnsUnexpectedRepositoryError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	mockRepo := &mockUserRepository{getErr: expectedErr}
	svc := NewUserService(mockRepo)

	_, err := svc.Login(
		context.Background(),
		"ganesh@example.com",
		"secret123",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
}
