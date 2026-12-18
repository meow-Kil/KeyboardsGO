package mapper

import (
	"github.com/meow-Kil/KeyboardsGO/internal/adapters/web/server/dto"
	"github.com/meow-Kil/KeyboardsGO/internal/core/domain"
)

func ToDto(keyboard *domain.Keyboard) *dto.Keyboard {
	return &dto.Keyboard{
		Id:         keyboard.Id,
		KeycapType: keyboard.KeycapType,
		BaseType:   keyboard.BaseType,
		SwitchType: keyboard.SwitchType,
		Color:      keyboard.Color,
	}
}

func FromDto(keyboard *dto.Keyboard) *domain.Keyboard {
	return &domain.Keyboard{
		Id:         keyboard.Id,
		KeycapType: keyboard.KeycapType,
		BaseType:   keyboard.BaseType,
		SwitchType: keyboard.SwitchType,
		Color:      keyboard.Color,
	}
}

func ToDtoList(keyboards []domain.Keyboard) []dto.Keyboard {
	return MapSlice(keyboards, ToDto)
}