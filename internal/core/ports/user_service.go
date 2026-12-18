package ports

import (
	"context"

	"github.com/meow-Kil/KeyboardsGO/internal/core/domain"
)

type UserService interface {
	Register(ctx context.Context, login, password string, isAdmin bool) (*domain.User, error)
	Authenticate(ctx context.Context, login, password string) (*domain.User, error)
	GetByLogin(ctx context.Context, login string) (*domain.User, error)
}