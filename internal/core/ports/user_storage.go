package ports

import (
	"context"

	"github.com/meow-Kil/KeyboardsGO/internal/core/domain"
)

type UserStorage interface {
	AddUser(ctx context.Context, login, passwordHash string, isAdmin bool) (*domain.User, error)
	GetUserByLogin(ctx context.Context, login string) (*domain.User, error)
}