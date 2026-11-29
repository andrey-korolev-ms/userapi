package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/andrey-korolev-ms/userapi/internal/domain"
)

type UserRepo interface {
	ByID(ctx context.Context, id int64) (domain.User, error)
}
type UserService struct {
	repo UserRepo
	log  *slog.Logger
}

func NewUserService(repo UserRepo, log *slog.Logger) *UserService {
	return &UserService{repo: repo, log: log}
}
func (s *UserService) GetByID(ctx context.Context, id int64) (domain.User, error) {
	if id <= 0 {
		return domain.User{}, fmt.Errorf("%w: id must be positive", domain.ErrInvalidInput)
	}
	u, err := s.repo.ByID(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("userService.GetByID %w", err)
	}
	s.log.DebugContext(ctx, "user fetched", "user_id", id)
	return u, nil
}
