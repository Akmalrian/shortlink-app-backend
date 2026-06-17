// @title           ShortLink API
// @version         1.0
// @description     URL shortener backend service built with Go, Gin, pgxpool, PostgreSQL, and Redis.
// @host            localhost:8080
// @BasePath        /api
//
// @securityDefinitions.apikey  ApiKeyAuth
// @in                          header
// @name                        Authorization
// @description                 Type "Bearer" followed by a space and the JWT access token.
package main

import (
	"log"

	_ "shortlink-app-backend/docs"
	"shortlink-app-backend/internal/config"
	"shortlink-app-backend/internal/controller"
	"shortlink-app-backend/internal/repository"
	"shortlink-app-backend/internal/router"
	"shortlink-app-backend/internal/service"
)

func main() {
	cfg := config.LoadConfig()

	db := config.NewDBPool(cfg)
	defer db.Close()

	rdb, err := config.ConnectRedis()
	if err != nil {
		log.Fatalf("config: unable to connect to redis: %v", err)
	}
	defer rdb.Close()

	authRepo := repository.NewAuthRepository(db)
	authService := service.NewAuthService(authRepo, rdb)
	authController := controller.NewAuthController(authService)

	linkRepo := repository.NewLinkRepository()
	linkService := service.NewLinkService(linkRepo, db, cfg.BaseURL)
	linkController := controller.NewLinkController(linkService)

	r := router.SetupRouter(&router.Controllers{
		AuthController: authController,
		LinkController: linkController,
	}, rdb)

	log.Printf("server running on http://localhost:%s", cfg.AppPort)
	log.Printf("swagger docs at  http://localhost:%s/swagger/index.html", cfg.AppPort)

	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
