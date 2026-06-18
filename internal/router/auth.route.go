package router

import (
	"shortlink-app-backend/internal/controller"
	"shortlink-app-backend/internal/middleware"
	"shortlink-app-backend/internal/repository"
	"shortlink-app-backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func AuthRouter(rg *gin.RouterGroup, db *pgxpool.Pool, rdb *redis.Client) {
	authRepo := repository.NewAuthRepository(db)
	authService := service.NewAuthService(authRepo, rdb)
	authController := controller.NewAuthController(authService)

	rg.POST("/register", authController.Register)
	rg.POST("/login", authController.Login)
	rg.DELETE("/logout", middleware.JWTAuth(rdb), authController.Logout)
}
