package ports

import (
	"context"

	"github.com/meow-Kil/KeyboardsGO/internal/core/domain"
)

type KeyboardService interface {
	GetAll(ctx context.Context) []domain.Keyboard
	Get(ctx context.Context, id uint) *domain.Keyboard
	New(ctx context.Context, keyboard domain.Keyboard) *domain.Keyboard
	Delete(ctx context.Context, id uint)
	Update(ctx context.Context, id uint, keyboard domain.Keyboard) *domain.Keyboard
}

type KeycapTypeService interface {
	GetAll(ctx context.Context) []domain.KeycapType
	Get(ctx context.Context, id uint) *domain.KeycapType
	Create(ctx context.Context, kt domain.KeycapType) *domain.KeycapType
	Update(ctx context.Context, id uint, kt domain.KeycapType) *domain.KeycapType
	Delete(ctx context.Context, id uint)
}