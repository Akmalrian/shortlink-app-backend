package middleware

import (
	"net/http"
	"strings"

	"shortlink-app-backend/internal/apperror"
	"shortlink-app-backend/internal/cache"
	"shortlink-app-backend/internal/response"
	"shortlink-app-backend/pkg"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func JWTAuth(rdb *redis.Client) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			response.Error(ctx, http.StatusUnauthorized, "missing or invalid authorization header")
			ctx.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		var isBlacklisted bool
		if cache.Get(ctx.Request.Context(), rdb, "blacklist:"+tokenString, &isBlacklisted) && isBlacklisted {
			response.Error(ctx, http.StatusUnauthorized, "token has been revoked, please login again")
			ctx.Abort()
			return
		}

		claims := &pkg.Claims{}
		validClaims, err := claims.VerifyJWT(tokenString)
		if err != nil {
			response.Error(ctx, http.StatusUnauthorized, apperror.ErrInvalidCredentials.Error())
			ctx.Abort()
			return
		}

		ctx.Set("claims", validClaims)
		ctx.Set("raw_token", tokenString)
		ctx.Next()
	}
}
