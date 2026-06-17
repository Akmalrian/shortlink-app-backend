package router

import (
	"shortlink-app-backend/internal/controller"
	"shortlink-app-backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Controllers struct {
	AuthController *controller.AuthController
	LinkController *controller.LinkController
}

func SetupRouter(controllers *Controllers, rdb *redis.Client) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Public redirect, di luar /api sesuai spesifikasi: GET /{slug}
	r.GET("/:slug", controllers.LinkController.RedirectToOriginal)

	api := r.Group("/api")
	{
		RegisterAuthRoutes(api, controllers.AuthController, rdb)
		RegisterLinkRoutes(api, controllers.LinkController, rdb)
	}

	return r
}
