package main

import (
	"context"
	"errors"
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
	mux.HandleFunc("GET /users/{id}", userH.GetByID)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	//--------------------------------

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info("http server started", "addr", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "err", err)
		}
	}()
	<-ctx.Done()
	log.Info("shutdown signal received")

	shutCtx, cancelShut := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancelShut()

	if err := server.Shutdown(shutCtx); err != nil {
		return fmt.Errorf("graceful shutdown %w", err)
	}
	log.Info("server stopped")
	return nil
}
