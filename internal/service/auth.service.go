package service

import (
	"context"
	"errors"
	"time"

	"shortlink-app-backend/internal/apperror"
	"shortlink-app-backend/internal/cache"
	"shortlink-app-backend/internal/dto"
	"shortlink-app-backend/internal/model"
	"shortlink-app-backend/internal/repository"
	"shortlink-app-backend/pkg"

	"github.com/redis/go-redis/v9"
)

type AuthService struct {
	authRepo repository.AuthRepository
	rdb      *redis.Client
}

func NewAuthService(authRepo repository.AuthRepository, rdb *redis.Client) *AuthService {
	return &AuthService{authRepo: authRepo, rdb: rdb}
}

func (as *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (dto.RegisterResponse, error) {
	if req.Email == "" || req.Password == "" {
		return dto.RegisterResponse{}, apperror.ErrCredentialsRequired
	}
	if len(req.Password) < 8 {
		return dto.RegisterResponse{}, apperror.ErrInvalidPassword
	}

	isExist, err := as.authRepo.CheckEmailExist(ctx, req.Email)
	if err != nil {
		return dto.RegisterResponse{}, apperror.ErrInternalServer
	}
	if isExist {
		return dto.RegisterResponse{}, apperror.ErrEmailRegistered
	}

	hashCfg := &pkg.HashConfig{}
	hashCfg.UseRecommended()
	hashedPassword := hashCfg.GenHash(req.Password)

	newUser := &model.Users{
		Email:    req.Email,
		Password: hashedPassword,
	}

	if err := as.authRepo.CreateUser(ctx, newUser); err != nil {
		return dto.RegisterResponse{}, apperror.ErrInternalServer
	}

	return dto.RegisterResponse{
		Message: "Registration successful",
		Email:   newUser.Email,
	}, nil
}

func (as *AuthService) Login(ctx context.Context, req dto.LoginRequest) (dto.LoginResponse, error) {
	if req.Email == "" || req.Password == "" {
		return dto.LoginResponse{}, apperror.ErrCredentialsRequired
	}

	user, err := as.authRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, apperror.ErrUserNotFound) {
			return dto.LoginResponse{}, apperror.ErrInvalidCredentials
		}
		return dto.LoginResponse{}, apperror.ErrInternalServer
	}

	hashCfg := &pkg.HashConfig{}
	if err := hashCfg.Compare(req.Password, user.Password); err != nil {
		return dto.LoginResponse{}, apperror.ErrInvalidCredentials
	}

	claims := pkg.NewClaims(user.ID, user.Email)
	token, err := claims.GenJWT()
	if err != nil {
		return dto.LoginResponse{}, apperror.ErrInternalServer
	}

	return dto.LoginResponse{
		Message: "Login successful",
		Token:   token,
		User: dto.UserDetails{
			ID:    user.ID,
			Email: user.Email,
		},
	}, nil
}

// Logout: blacklist token pakai cache generik, TTL disamakan sama sisa umur token-nya
// (jadi key di Redis otomatis hilang pas tokennya sendiri sudah expired).
func (as *AuthService) Logout(ctx context.Context, tokenString string) error {
	claims := &pkg.Claims{}
	validClaims, err := claims.VerifyJWT(tokenString)
	if err != nil {
		return apperror.ErrInvalidCredentials
	}

	ttl := time.Until(validClaims.ExpiresAt.Time)
	if ttl <= 0 {
		return nil
	}

	cache.Set(ctx, as.rdb, "blacklist:"+tokenString, true, ttl)
	return nil
}
