package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	allowedOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "*"
	}
	origins := strings.Split(allowedOrigins, ",")

	return func(ctx *gin.Context) {
		origin := ctx.GetHeader("Origin")

		if allowedOrigins == "*" {
			ctx.Header("Access-Control-Allow-Origin", "*")
		} else {
			for _, o := range origins {
				if strings.TrimSpace(o) == origin {
					ctx.Header("Access-Control-Allow-Origin", origin)
					break
				}
			}
		}

		ctx.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		ctx.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		ctx.Header("Access-Control-Allow-Credentials", "true")

		if ctx.Request.Method == http.MethodOptions {
			ctx.AbortWithStatus(http.StatusNoContent)
			return
		}

		ctx.Next()
	}
}
