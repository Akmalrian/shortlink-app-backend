package main

import (
	"fmt"
	"log"
	"os"

	"shortlink-app-backend/docs"
	"shortlink-app-backend/internal/config"
	"shortlink-app-backend/internal/router"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title						ShortLink API
// @version						1.0
// @description					Backend URL shortener dengan Gin, pgxpool, dan Redis

// @license.name				MIT

// @host						localhost:8080
// @BasePath					/api

// @securityDefinitions.apikey  ApiKeyAuth
// @in                          header
// @name                        Authorization
// @description                 Masukkan token dengan format: Bearer <token>

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Error loading env. \ncause: %s", err.Error())
	}

	app := gin.Default()

	// Koneksi database
	db, err := config.ConnectPsql()
	if err != nil {
		log.Fatalf("DB connection error. \ncause: %s", err.Error())
	}
	defer db.Close()
	log.Println("DB Connected")

	// Koneksi Redis
	rdb, err := config.ConnectRedis()
	if err != nil {
		log.Printf("Redis connection error. \ncause: %s", err.Error())
		return
	}
	defer rdb.Close()
	log.Println("Redis Connected")

	// Setup swagger
	docs.SwaggerInfo.Host = fmt.Sprintf("%s:%s", os.Getenv("APP_HOST"), os.Getenv("APP_PORT"))
	app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Setup router
	router.InitRouter(app, db, rdb, os.Getenv("APP_BASE_URL"))

	log.Printf("Starting server on %s:%s...", os.Getenv("APP_HOST"), os.Getenv("APP_PORT"))
	if err := app.Run(fmt.Sprintf(":%s", os.Getenv("APP_PORT"))); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
