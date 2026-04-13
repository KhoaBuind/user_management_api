package middleware

import (
	"net/http"
	"strings"
	"user_management_api/pkg/auth"
	"user_management_api/pkg/cache"

	"github.com/gin-gonic/gin"
)

var (
	jwtService   auth.TokenService
	cacheService cache.RedisCacheService
)

func IniAuthMiddleware(Jwt auth.TokenService, cache cache.RedisCacheService) {
	jwtService = Jwt
	cacheService = cache
}

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid Authorization header",
			})
			return
		}
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		_, claims, err := jwtService.ParseAccessToken(tokenString)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid Authorization header",
			})
			return
		}

		payload, err := jwtService.DecryptAccessToken(tokenString)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid Authorization header",
			})
			return
		}

		if jti, ok := claims["jti"].(string); ok {
			key := "blacklist:" + jti
			exits, err := cacheService.Exits(key)
			if err == nil && exits {
				ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": "Token revoked",
				})
				return
			}

		}
		ctx.Set("user_uuid", payload.UserUUID)
		ctx.Set("email", payload.Email)
		ctx.Set("role", payload.Role)

		ctx.Next()
	}
}
