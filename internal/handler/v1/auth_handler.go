package v1handler

import (
	"net/http"
	v1dto "user_management_api/internal/dto/v1"
	v1service "user_management_api/internal/service/v1"
	"user_management_api/internal/utils"
	"user_management_api/internal/validation"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service v1service.AuthService
}

func NewAuthHandler(service v1service.AuthService) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

func (ah *AuthHandler) Login(ctx *gin.Context) {
	var input v1dto.LoginRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}

	accessToken, refreshToken, err := ah.service.Login(ctx, input.Email, input.Password)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	response := v1dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	utils.ResponseSuccess(ctx, http.StatusOK, "Login successfully", response)
}
func (ah *AuthHandler) Logout(ctx *gin.Context) {
	var input v1dto.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}

	if err := ah.service.Logout(ctx, input.RefreshToken); err != nil {
		utils.ResponseError(ctx, err)
		return
	}
	utils.ResponseSuccess(ctx, http.StatusOK, "Logout successfully")

}
func (ah *AuthHandler) RefreshToken(ctx *gin.Context) {

	var input v1dto.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}
	accessToken, refreshToken, err := ah.service.RefreshToken(ctx, input.RefreshToken)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	response := v1dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}
	utils.ResponseSuccess(ctx, http.StatusOK, "Gen refresh token successfully", response)

}

func (ah *AuthHandler) ForgotPassword(ctx *gin.Context) {
	var input v1dto.ForgotPasswordRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}
	err := ah.service.ForgotPassword(ctx, input.Email)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}
	utils.ResponseSuccess(ctx, http.StatusOK, "Reset link to email successfully")
}

func (ah *AuthHandler) ResetPassword(ctx *gin.Context) {
	var input v1dto.ResetPasswordRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		utils.ResponseValidationError(ctx, validation.HandleValidationError(err))
		return
	}
	err := ah.service.ResetPassword(ctx, input.Code, input.Password)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}
	utils.ResponseSuccess(ctx, http.StatusOK, "Reset password successfully")
}
