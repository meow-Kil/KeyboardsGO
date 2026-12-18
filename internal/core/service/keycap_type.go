package service

import (
	"context"

	"github.com/meow-Kil/KeyboardsGO/internal/core/domain"
	"github.com/meow-Kil/KeyboardsGO/internal/core/ports"
)

type KeycapType struct {
	storage ports.KeycapTypeStorage
}

func NewKeycapType(storage ports.KeycapTypeStorage) *KeycapType {
	return &KeycapType{storage: storage}
}

func (s *KeycapType) GetAll(ctx context.Context) []domain.KeycapType {
	return s.storage.GetKeycapTypes(ctx)
}

func (s *KeycapType) Get(ctx context.Context, id uint) *domain.KeycapType {
	return s.storage.GetKeycapTypeByID(ctx, id)
}

func (s *KeycapType) Create(ctx context.Context, kt domain.KeycapType) *domain.KeycapType {
	created := s.storage.AddKeycapType(ctx, kt)
	return &created
}

func (s *KeycapType) Update(ctx context.Context, id uint, kt domain.KeycapType) *domain.KeycapType {
	return s.storage.UpdateKeycapType(ctx, id, kt)
}

func (s *KeycapType) Delete(ctx context.Context, id uint) {
	s.storage.DeleteKeycapType(ctx, id)
}