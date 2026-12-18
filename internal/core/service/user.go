package service

import (
	"context"

	"golang.org/x/crypto/bcrypt"

	"github.com/meow-Kil/KeyboardsGO/internal/core/domain"
	"github.com/meow-Kil/KeyboardsGO/internal/core/ports"
)

type User struct {
	storage ports.UserStorage
}

func NewUser(storage ports.UserStorage) *User {
	return &User{storage: storage}
}

func (s *User) Register(ctx context.Context, login, password string, isAdmin bool) (*domain.User, error) {
	if login == "" || password == "" {
		return nil, ports.ErrInvalidInput
	}

	existing, err := s.storage.GetUserByLogin(ctx, login)
	if err == nil && existing != nil {
		return nil, ports.ErrUserExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	return s.storage.AddUser(ctx, login, string(hash), isAdmin)
}

func (s *User) Authenticate(ctx context.Context, login, password string) (*domain.User, error) {
	user, err := s.storage.GetUserByLogin(ctx, login)
	if err != nil || user == nil {
		return nil, ports.ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ports.ErrInvalidCredentials
	}
	return user, nil
}

func (s *User) GetByLogin(ctx context.Context, login string) (*domain.User, error) {
	return s.storage.GetUserByLogin(ctx, login)
}