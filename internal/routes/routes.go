package routes

import (
	"net/http"
	"user_management_api/internal/middleware"
	v1routes "user_management_api/internal/routes/v1"
	"user_management_api/internal/utils"
	"user_management_api/pkg/auth"
	"user_management_api/pkg/cache"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

type Router interface {
	Register(r *gin.RouterGroup)
}

func RegisterRoutes(r *gin.Engine, tokenService auth.TokenService, cacheService cache.RedisCacheService, routers ...Router) {

	httpLogger := utils.NewLoggerWithPath("http.log", "info")
	recoverLogger := utils.NewLoggerWithPath("recovery.log", "warning")
	rateLimiterLoger := utils.NewLoggerWithPath("ratelimiter.log", "warning")

	r.Use(gzip.Gzip(gzip.DefaultCompression))
	r.Use(
		middleware.RateLimitingMiddleware(rateLimiterLoger),
		middleware.TraceMiddleware(),
		middleware.LoggerMiddleware(httpLogger),
		middleware.RecoveryMiddleware(recoverLogger),
		middleware.ApiKeyMiddleware(),
	)

	v1api := r.Group("/api/v1")

	middleware.IniAuthMiddleware(tokenService, cacheService)

	protected := v1api.Group("")
	protected.Use(middleware.AuthMiddleware())
	for _, router := range routers {
		switch router := router.(type) {
		case *v1routes.AuthRoutes:
			router.Register(v1api)
		default:
			router.Register(protected)
		}
	}

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Not Found",
			"message": "resource not found",
			"path":    c.Request.URL.Path,
		})
	})
}
