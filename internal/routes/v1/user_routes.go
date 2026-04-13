package v1routes

import (
	"user_management_api/internal/handler/v1"

	"github.com/gin-gonic/gin"
)

type UserRoutes struct {
	handler *v1handler.UserHandler
}

func NewUserRoutes(handler *v1handler.UserHandler) *UserRoutes {
	return &UserRoutes{
		handler: handler,
	}
}

func (ur *UserRoutes) Register(r *gin.RouterGroup) {
	user := r.Group("/user")
	{
		user.GET("", ur.handler.GetAllUsers)
		user.POST("", ur.handler.CreateUser)
		user.GET("/:uuid", ur.handler.GetUserByUUID)
		user.GET("/soft-deleted", ur.handler.GetUserSoftDeleted)
		user.PUT("/:uuid", ur.handler.UpdateUser)
		user.DELETE("/:uuid", ur.handler.SoftDeleteUser)
		user.PUT("/:uuid/restore", ur.handler.RestoreUser)
		user.DELETE("/:uuid/trash", ur.handler.DeleteUser)
	}
}
