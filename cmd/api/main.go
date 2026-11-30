package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/andrey-korolev-ms/userapi/internal/config"
	"github.com/andrey-korolev-ms/userapi/internal/handler"
	"github.com/andrey-korolev-ms/userapi/internal/repository"
	"github.com/andrey-korolev-ms/userapi/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
	}
}

func run() error {
	// ctx отменится по Ctrl+C / SIGTERM (в k8s прилетает именно SIGTERM)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(log)
	pool, err := pgxpool.New(ctx, cfg.DSN)
	if err != nil {
		return fmt.Errorf("pgxpool.New: %w", err)
	}
	defer pool.Close()
	pingCtx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		return fmt.Errorf("db ping %w", err)
	}
	// ---- wiring: единственное место, где знают обо всех слоях ----
	userRepo := repository.NewUserRepo(pool)
	userSvc := service.NewUserService(userRepo, log)
	userH := handler.NewUserHandler(userSvc, log)

	mux := http.NewServeMux()
	mux.HandleFunc("")
}
