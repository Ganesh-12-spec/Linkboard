package service

import (
	"context"
	"errors"

	"github.com/Ganesh-12-spec/Linkboard/internal/repository"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type userRepository interface {
	CreateUser(ctx context.Context, name, email, passwordHash string) (repository.User, error)
	GetUserByEmail(ctx context.Context, email string) (repository.User, error)
}

type UserService struct {
	repo userRepository
}

func NewUserService(repo userRepository) UserService {
	return UserService{repo: repo}
}

func (s UserService) CreateUser(
	ctx context.Context,
	name, email, password string,
) (repository.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return repository.User{}, err
	}

	user, err := s.repo.CreateUser(
		ctx,
		name,
		email,
		string(hashedPassword),
	)
	if err != nil {
		return repository.User{}, err
	}

	return user, nil
}

var ErrInvalidCredentials = errors.New("invalid email or password")

func (s UserService) Login(
	ctx context.Context,
	email, password string,
) (repository.User, error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repository.User{}, ErrInvalidCredentials
		}

		return repository.User{}, err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return repository.User{}, ErrInvalidCredentials
		}

		return repository.User{}, err
	}

	return user, nil
}
