package service

import (
	"context"

	"github.com/meow-Kil/KeyboardsGO/internal/core/domain"
	"github.com/meow-Kil/KeyboardsGO/internal/core/ports"
)

type Keyboard struct {
	storage ports.KeyboardStorage
}

func NewKeyboard(storage ports.KeyboardStorage) *Keyboard {
	return &Keyboard{storage: storage}
}

func (a *Keyboard) GetAll(ctx context.Context) []domain.Keyboard {
	return a.storage.Get(ctx)
}

func (a *Keyboard) Get(ctx context.Context, id uint) *domain.Keyboard {
	return a.storage.GetById(ctx, id)
}

func (a *Keyboard) New(ctx context.Context, keyboard domain.Keyboard) *domain.Keyboard {
	keyboard = a.storage.Add(ctx, keyboard)
	return &keyboard
}

func (a *Keyboard) Delete(ctx context.Context, id uint) {
	a.storage.Remove(ctx, id)
}

func (a *Keyboard) Update(ctx context.Context, id uint, keyboard domain.Keyboard) *domain.Keyboard {
	return a.storage.Update(ctx, id, keyboard)
}