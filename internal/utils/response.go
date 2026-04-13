package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorCode string

const (
	ErrCodeBadRequest    ErrorCode = "BAD_REQUEST"
	ErrCodeNotFound      ErrorCode = "NOT_FOUND"
	ErrCodeInternal      ErrorCode = "INTERNAL_SERVER_ERROR"
	ErrCodeConflict      ErrorCode = "CONFLICT"
	ErrCodeUnauthorized  ErrorCode = "UNAUTHORIZED"
	ErrCodeTooMayRequest ErrorCode = "TOO_MAY_REQUEST"
)

type AppError struct {
	Code    ErrorCode
	Message string
	Err     error
}

type APIResponse struct {
	Status     string `json:"status"`
	Message    string `json:"message,omitempty"`
	Data       any    `json:"data,omitempty"`
	Pagination any    `json:"pagination,omitempty"`
}

func (ae *AppError) Error() string {
	return ""
}
func NewError(message string, code ErrorCode) error {
	return &AppError{
		Code:    code,
		Message: CapitalizeFirst(message),
	}
}

func WrapError(message string, code ErrorCode, err error) error {
	return &AppError{
		Code:    code,
		Message: CapitalizeFirst(message),
		Err:     err,
	}
}

func ResponseError(ctx *gin.Context, err error) {
	if appErr, ok := err.(*AppError); ok {
		status := httpStatusCodeFromCode(appErr.Code)
		response := gin.H{
			"error": CapitalizeFirst(appErr.Message),
			"code":  appErr.Code,
		}
		if appErr.Err != nil {
			response["detail"] = appErr.Err.Error()
		}
		ctx.JSON(status, response)
		return
	}
	ctx.JSON(http.StatusInternalServerError, gin.H{
		"error": err.Error(),
		"code":  ErrCodeInternal,
	})

}

func ResponseSuccess(ctx *gin.Context, status int, message string, data ...any) {
	response := APIResponse{
		Status:  CapitalizeFirst("success"),
		Message: CapitalizeFirst(message),
	}
	if len(data) > 0 && data[0] != nil {
		if m, ok := data[0].(map[string]any); ok {
			if p, exists := m["pagination"]; exists {
				response.Pagination = p
			}

			if d, exists := m["data"]; exists {
				response.Data = d
			} else {
				response.Data = m
			}
		} else {
			response.Data = data[0]
		}
	}
	ctx.JSON(status, response)
}
func ResponseStatusCode(ctx *gin.Context, status int) {
	ctx.Status(status)
}

func ResponseValidationError(ctx *gin.Context, data any) {
	ctx.JSON(http.StatusBadRequest, data)
}

func httpStatusCodeFromCode(code ErrorCode) int {
	switch code {
	case ErrCodeBadRequest:
		return http.StatusBadRequest
	case ErrCodeNotFound:
		return http.StatusNotFound
	case ErrCodeConflict:
		return http.StatusConflict
	case ErrCodeUnauthorized:
		return http.StatusUnauthorized
	case ErrCodeTooMayRequest:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}
