package app

import (
	"user_management_api/internal/handler/v1"
	"user_management_api/internal/repository"
	"user_management_api/internal/routes"
	"user_management_api/internal/routes/v1"
	"user_management_api/internal/service/v1"
	"user_management_api/pkg/auth"
	"user_management_api/pkg/cache"
	"user_management_api/pkg/mail"
	"user_management_api/pkg/rabbitmq"
)

type AuthModule struct {
	routes routes.Router
}

func NewAuthModule(ctx *ModuleContext, tokenService auth.TokenService, cacheService cache.RedisCacheService, mailService mail.EmailServiceProvider, rabbitmqService rabbitmq.RabbitMQService) *AuthModule {
	UserRepo := repository.NewSqlUserRepository(ctx.DB)
	authService := v1service.NewAuthService(UserRepo, tokenService, cacheService, mailService, rabbitmqService)
	authHandler := v1handler.NewAuthHandler(authService)
	authRoutes := v1routes.NewAuthRoutes(authHandler)

	return &AuthModule{routes: authRoutes}
}

func (m *AuthModule) Routes() routes.Router {
	return m.routes
}
