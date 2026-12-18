package ports

import (
	"context"

	"github.com/meow-Kil/KeyboardsGO/internal/core/domain"
)

type KeycapTypeStorage interface {
	AddKeycapType(ctx context.Context, kt domain.KeycapType) domain.KeycapType
	GetKeycapTypes(ctx context.Context) []domain.KeycapType
	GetKeycapTypeByID(ctx context.Context, id uint) *domain.KeycapType
	UpdateKeycapType(ctx context.Context, id uint, kt domain.KeycapType) *domain.KeycapType
	DeleteKeycapType(ctx context.Context, id uint)
}