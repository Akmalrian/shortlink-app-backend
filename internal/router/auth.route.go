package router

import (
	"shortlink-app-backend/internal/controller"
	"shortlink-app-backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RegisterAuthRoutes(rg *gin.RouterGroup, authController *controller.AuthController, rdb *redis.Client) {
	rg.POST("/register", authController.Register)
	rg.POST("/login", authController.Login)
	rg.DELETE("/logout", middleware.JWTAuth(rdb), authController.Logout)
}
