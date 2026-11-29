package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/andrey-korolev-ms/userapi/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	db *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) ByID(ctx context.Context, id int64) (domain.User, error) {
	const q = `SELECT id, email, name FROM users WHERE id = $1`
	var u domain.User
	err := r.db.QueryRow(ctx, q, id).Scan(&u.ID, &u.Email, &u.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		// наружу отдаем доменную ошибку, а не ошибку драйвера
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("userRepo.ByID %w:", err)
	}
	return u, nil
}
