package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/meow-Kil/KeyboardsGO/internal/adapters/storage"
	"github.com/meow-Kil/KeyboardsGO/internal/adapters/web/server"
	"github.com/meow-Kil/KeyboardsGO/internal/config"
	"github.com/meow-Kil/KeyboardsGO/internal/core/service"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()

	_storage, err := storage.NewPostgresStorage(ctx, cfg.DBDSN)
	if err != nil {
		log.Fatalf("init storage: %v", err)
	}
	defer _storage.Close()

	_keyboardService := service.NewKeyboard(_storage)
	_keycapTypeService := service.NewKeycapType(_storage)
	_userService := service.NewUser(_storage)

	srv := server.New(
		cfg.HTTPAddr,
		_keyboardService,
		_keycapTypeService,
		_userService,
		"./static",
	)

	if err := srv.Run(ctx); err != nil {
		log.Fatalf("server: %v", err)
	}
	log.Println("server stopped gracefully")
}