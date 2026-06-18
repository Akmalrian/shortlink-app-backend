package router

import (
	"net/http"

	"shortlink-app-backend/internal/middleware"
	"shortlink-app-backend/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func InitRouter(router *gin.Engine, db *pgxpool.Pool, rdb *redis.Client, baseURL string) {
	// middleware global
	router.Use(middleware.CORSMiddleware)

	routeApi := router.Group("/api")
	AuthRouter(routeApi, db, rdb)
	linkController := LinkRouter(routeApi, db, rdb, baseURL)

	// Public redirect, di luar /api sesuai requirement: GET /{slug}
	router.GET("/:slug", linkController.RedirectToOriginal)

	// fallback
	router.NoRoute(func(ctx *gin.Context) {
		response.Error(ctx, http.StatusNotFound, "route not found")
	})
}
