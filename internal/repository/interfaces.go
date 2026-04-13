package repository

import (
	"context"
	"user_management_api/internal/db/sqlc"

	"github.com/google/uuid"
)

type UserRepository interface {
	GetList(ctx context.Context, search string, page, pageSize int32) ([]sqlc.User, error)
	GetAll(ctx context.Context, search string, deleted bool, orderBy, sort string, page, pageSize int32) ([]sqlc.User, error)
	CountUser(ctx context.Context, search string, deleted bool) (int64, error)
	Create(ctx context.Context, input sqlc.CreateUserParams) (sqlc.User, error)
	FindByUUID(ctx context.Context, uuid uuid.UUID) (sqlc.User, error)
	Update(ctx context.Context, input sqlc.UpdateUserParams) (sqlc.User, error)
	SoftDeleteUser(ctx context.Context, uuid uuid.UUID) (sqlc.User, error)
	Delete(ctx context.Context, uuid uuid.UUID) (sqlc.User, error)
	Restore(ctx context.Context, uuid uuid.UUID) (sqlc.User, error)
	FindByEmail(ctx context.Context, email string) (sqlc.User, error)
	UpdatePassword(ctx context.Context, input sqlc.UpdatePasswordParams) (sqlc.User, error)
}
