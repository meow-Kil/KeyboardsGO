package ports

import (
	"context"

	"github.com/meow-Kil/KeyboardsGO/internal/core/domain"
)

type KeyboardStorage interface {
	Add(ctx context.Context, k domain.Keyboard) domain.Keyboard
	Get(ctx context.Context) []domain.Keyboard
	GetById(ctx context.Context, id uint) *domain.Keyboard
	Remove(ctx context.Context, id uint)
	Update(ctx context.Context, id uint, keyboard domain.Keyboard) *domain.Keyboard
}