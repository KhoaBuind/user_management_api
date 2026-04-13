package v1handler

import (
	"log"
	"net/http"
	"user_management_api/internal/dto/v1"
	v1service "user_management_api/internal/service/v1"
	"user_management_api/internal/utils"
	"user_management_api/internal/validation"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
	service v1service.UserService
}

func NewUserHandler(service v1service.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

func (uh *UserHandler) GetAllUsers(ctx *gin.Context) {
	var params v1dto.GetUserParams

	value, _ := ctx.Get("email")

	log.Printf("email form token %s", value)

	err := ctx.ShouldBindQuery(&params)
	if err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}

	users, total, err := uh.service.GetAllUsers(ctx, params.Search, params.Deleted, params.OrderBy, params.Sort, params.Page, params.Limit)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	userDtos := v1dto.MapUsersToDTO(users)

	paginationResponse := utils.NewPaginationResponse(userDtos, params.Page, params.Limit, total)

	utils.ResponseSuccess(ctx, http.StatusOK, "get user successfully", paginationResponse)

}

func (uh *UserHandler) CreateUser(ctx *gin.Context) {
	var input v1dto.CreateUserInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}
	user := input.MapCreateInputToModel()
	result, err := uh.service.CreateUser(ctx, user)

	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	userDto := v1dto.MapUserToDTO(result)

	utils.ResponseSuccess(ctx, http.StatusCreated, "User Created successfully", userDto)
}

func (uh *UserHandler) GetUserByUUID(ctx *gin.Context) {

	var parameter v1dto.GetUserByUUIDRequest
	if err := ctx.ShouldBindUri(&parameter); err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}

	userUuid, err := uuid.Parse(parameter.UUID)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	user, err := uh.service.GetUserByUUID(ctx, userUuid)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}
	userDto := v1dto.MapUserToDTO(user)

	utils.ResponseSuccess(ctx, http.StatusOK, "Get User Successfully", userDto)
}

func (uh *UserHandler) UpdateUser(ctx *gin.Context) {
	var parameter v1dto.GetUserByUUIDRequest
	if err := ctx.ShouldBindUri(&parameter); err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}

	userUuid, err := uuid.Parse(parameter.UUID)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	var input v1dto.UpdateUserInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}

	user := input.MapUpdateInputToModel(userUuid)
	updatedUser, err := uh.service.UpdateUser(ctx, user)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	userDto := v1dto.MapUserToDTO(updatedUser)

	utils.ResponseSuccess(ctx, http.StatusOK, "Update user successfully", userDto)
}

func (uh *UserHandler) DeleteUser(ctx *gin.Context) {

	var parameter v1dto.GetUserByUUIDRequest
	if err := ctx.ShouldBindUri(&parameter); err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}

	userUuid, err := uuid.Parse(parameter.UUID)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	err = uh.service.DeleteUser(ctx, userUuid)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	utils.ResponseStatusCode(ctx, http.StatusNoContent)
}

func (uh *UserHandler) SoftDeleteUser(ctx *gin.Context) {

	var parameter v1dto.GetUserByUUIDRequest
	if err := ctx.ShouldBindUri(&parameter); err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}

	userUuid, err := uuid.Parse(parameter.UUID)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	softDeleteUser, err := uh.service.SoftDeleteUser(ctx, userUuid)
	userDto := v1dto.MapUserToDTO(softDeleteUser)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	utils.ResponseSuccess(ctx, http.StatusNoContent, "user deleted successfully ", userDto)
}

func (uh *UserHandler) RestoreUser(ctx *gin.Context) {

	var parameter v1dto.GetUserByUUIDRequest
	if err := ctx.ShouldBindUri(&parameter); err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}

	userUuid, err := uuid.Parse(parameter.UUID)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	restoreUser, err := uh.service.RestoreUser(ctx, userUuid)
	userDto := v1dto.MapUserToDTO(restoreUser)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	utils.ResponseSuccess(ctx, http.StatusOK, "restore user successfully", userDto)

}

func (uh *UserHandler) GetUserSoftDeleted(ctx *gin.Context) {
	var params v1dto.GetUserParams
	err := ctx.ShouldBindQuery(&params)
	if err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}

	users, total, err := uh.service.GetAllUsers(ctx, params.Search, true, params.OrderBy, params.Sort, params.Page, params.Limit)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	userDtos := v1dto.MapUsersToDTO(users)

	paginationResponse := utils.NewPaginationResponse(userDtos, params.Page, params.Limit, total)

	utils.ResponseSuccess(ctx, http.StatusOK, "get user successfully", paginationResponse)
}
