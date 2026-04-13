package v1dto

import (
	"user_management_api/internal/db/sqlc"
	"user_management_api/internal/utils"

	"github.com/google/uuid"
)

type UserDTO struct {
	UUID      string `json:"uuid"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Age       *int32 `json:"age"`
	Status    string `json:"status"`
	Level     string `json:"level"`
	CreatedAt string `json:"created_at"`
}

type CreateUserInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email,email_advanced"`
	Age      int32  `json:"age" binding:"omitempty,gt=0"`
	Password string `json:"password" binding:"required,password_strong"`
	Status   int32  `json:"status" binding:"required,oneof=1 2 3"`
	Level    int32  `json:"level" binding:"required,oneof=1 2 3"`
}

type UpdateUserInput struct {
	Name     *string `json:"name" binding:"omitempty"`
	Age      *int32  `json:"age" binding:"omitempty,gt=0"`
	Password *string `json:"password" binding:"omitempty,password_strong"`
	Status   *int32  `json:"status" binding:"omitempty,oneof=1 2"`
	Level    *int32  `json:"level" binding:"omitempty,oneof=1 2"`
}

type GetUserByUUIDRequest struct {
	UUID string `uri:"uuid" binding:"uuid"`
}
type GetUserParams struct {
	Search  string `form:"search" binding:"omitempty,min=3,max=50,search"`
	Deleted bool   `form:"deleted" binding:"omitempty,oneof=0 1"`
	OrderBy string `form:"order_by" binding:"omitempty"`
	Sort    string `form:"sort" binding:"omitempty,oneof=ASC DESC"`
	Page    int32  `form:"page" binding:"omitempty,gte=1"`
	Limit   int32  `form:"limit" binding:"omitempty,gte=1,lte=500"`
}

func (input *CreateUserInput) MapCreateInputToModel() sqlc.CreateUserParams {
	return sqlc.CreateUserParams{
		Email:    input.Email,
		Password: input.Password,
		Fullname: input.Name,
		Age:      utils.ConvertIntToInt32(input.Age),
		Status:   int32(input.Status),
		Level:    int32(input.Level),
	}
}

func MapUserToDTO(user sqlc.User) *UserDTO {
	dto := &UserDTO{
		UUID:      user.Uuid.String(),
		Email:     user.Email,
		Name:      user.Fullname,
		Status:    mapStatusText(int(user.Status)),
		Level:     mapLevelText(int(user.Level)),
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
	}
	if user.Age != nil {
		age := *user.Age
		dto.Age = &age
	}
	return dto
}

func MapUsersToDTO(users []sqlc.User) []UserDTO {
	dtos := make([]UserDTO, 0, len(users))
	for _, user := range users {
		dtos = append(dtos, *MapUserToDTO(user))
	}
	return dtos
}

func (input *UpdateUserInput) MapUpdateInputToModel(userUuid uuid.UUID) sqlc.UpdateUserParams {
	return sqlc.UpdateUserParams{
		Password: input.Password,
		Fullname: input.Name,
		Age:      input.Age,
		Status:   input.Status,
		Level:    input.Level,
		Uuid:     userUuid,
	}
}

func mapStatusText(status int) string {
	switch status {
	case 1:
		return "Show"
	case 2:
		return "Hide"
	case 3:
		return "Banned"
	default:
		return "None"
	}
}

func mapLevelText(level int) string {
	switch level {
	case 1:
		return "Admin"
	case 2:
		return "Moderator"
	case 3:
		return "Member"
	default:
		return "None"
	}
}
