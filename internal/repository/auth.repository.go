package repository

import (
	"context"
	"errors"

	"shortlink-app-backend/internal/apperror"
	"shortlink-app-backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthRepository interface {
	CreateUser(ctx context.Context, user *model.Users) error
	CheckEmailExist(ctx context.Context, email string) (bool, error)
	GetUserByEmail(ctx context.Context, email string) (model.Users, error)
}

type authRepository struct {
	db *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) AuthRepository {
	return &authRepository{db: db}
}

func (ar *authRepository) CreateUser(ctx context.Context, user *model.Users) error {
	query := `INSERT INTO users (email, password) VALUES ($1, $2) RETURNING id, created_at`
	return ar.db.QueryRow(ctx, query, user.Email, user.Password).Scan(&user.ID, &user.CreatedAt)
}

func (ar *authRepository) CheckEmailExist(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	var exists bool
	err := ar.db.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (ar *authRepository) GetUserByEmail(ctx context.Context, email string) (model.Users, error) {
	query := `SELECT id, email, password, created_at FROM users WHERE email = $1`
	var user model.Users
	err := ar.db.QueryRow(ctx, query, email).Scan(&user.ID, &user.Email, &user.Password, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Users{}, apperror.ErrUserNotFound
		}
		return model.Users{}, err
	}
	return user, nil
}
