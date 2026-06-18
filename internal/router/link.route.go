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

func LinkRouter(rg *gin.RouterGroup, db *pgxpool.Pool, rdb *redis.Client, baseURL string) *controller.LinkController {
	linkRepo := repository.NewLinkRepository()
	linkService := service.NewLinkService(linkRepo, db, baseURL)
	linkController := controller.NewLinkController(linkService)

	links := rg.Group("/links", middleware.JWTAuth(rdb))
	{
		links.POST("", linkController.CreateLink)
		links.GET("", linkController.GetUserLinks)
		links.DELETE("/:id", linkController.DeleteLink)
	}

	return linkController
}
