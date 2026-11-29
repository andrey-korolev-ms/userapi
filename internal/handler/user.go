package handler

import (
	"context"
	"log/slog"

	"github.com/andrey-korolev-ms/userapi/internal/domain"
)

type UserService interface {
	GetByID(ctx context.Context, id int64) (domain.User, error)
}

type UserHandler struct {
	svc UserService
	log *slog.Logger
}

func NewUserHandler(svc UserService, log *slog.Logger) *UserHandler {
	return &UserHandler{svc: svc, log: log}
}
