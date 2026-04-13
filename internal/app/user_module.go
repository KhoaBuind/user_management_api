package app

import (
	"user_management_api/internal/handler/v1"
	"user_management_api/internal/repository"
	"user_management_api/internal/routes"
	"user_management_api/internal/routes/v1"
	"user_management_api/internal/service/v1"
)

type UserModule struct {
	routes routes.Router
}

func NewUserModule(ctx *ModuleContext) *UserModule {
	userRepo := repository.NewSqlUserRepository(ctx.DB)
	userService := v1service.NewUserService(userRepo, ctx.Redis)
	userHandler := v1handler.NewUserHandler(userService)
	userRoutes := v1routes.NewUserRoutes(userHandler)

	return &UserModule{routes: userRoutes}
}

func (userModule *UserModule) Routes() routes.Router {
	return userModule.routes
}
