package repository

import (
	"context"
	"fmt"
	"user_management_api/internal/db"
	"user_management_api/internal/db/sqlc"

	"github.com/google/uuid"
)

type SqlUserRepository struct {
	db sqlc.Querier
}

func NewSqlUserRepository(db sqlc.Querier) UserRepository {
	return &SqlUserRepository{
		db: db,
	}
}

func (ur *SqlUserRepository) GetList(ctx context.Context, search string, page int32, pageSize int32) ([]sqlc.User, error) {
	user, err := ur.db.ListUsers(ctx, sqlc.ListUsersParams{
		Limit:  int32(pageSize),
		Offset: int32(page),
		Search: &search,
	})
	if err != nil {
		return []sqlc.User{}, err
	}
	return user, nil
}

func (ur *SqlUserRepository) GetAll(ctx context.Context, search string, deleted bool, orderBy, sort string, page, pageSize int32) ([]sqlc.User, error) {
	sql := `
		SELECT * FROM users WHERE deleted_at IS NULL
		AND (
			$1 ::TEXT IS NULL
			OR $1 ::TEXT = ''
			OR email ILIKE '%' || $1 || '%'
			OR fullname ILIKE '%' || $1 || '%'
		)`

	if deleted {
		sql += " AND deleted_at IS NOT NULL"
	} else {
		sql += " AND deleted_at IS NULL"
	}

	order := "ASC"
	if sort == "DESC" {
		order = "DESC"
	}
	switch orderBy {
	case "id", "created_at":
		sql += fmt.Sprintf(" ORDER BY %s %s", orderBy, order)
	default:
		sql += " ORDER BY id ASC"
	}

	sql += " LIMIT $2 OFFSET $3"

	rows, err := db.DBPool.Query(ctx, sql, search, pageSize, page)

	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []sqlc.User{}
	for rows.Next() {
		var i sqlc.User
		if err := rows.Scan(
			&i.ID,
			&i.Uuid,
			&i.Email,
			&i.Password,
			&i.Fullname,
			&i.Age,
			&i.Status,
			&i.Level,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.DeletedAt,
		); err != nil {
			return nil, err
		}
		users = append(users, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func (ur *SqlUserRepository) Create(ctx context.Context, userParams sqlc.CreateUserParams) (sqlc.User, error) {
	user, err := ur.db.CreateUser(ctx, userParams)
	if err != nil {
		return sqlc.User{}, err
	}
	return user, nil
}

func (ur *SqlUserRepository) FindByUUID(ctx context.Context, uuid uuid.UUID) (sqlc.User, error) {
	user, err := ur.db.GetUserByUuid(ctx, uuid)
	if err != nil {
		return sqlc.User{}, err
	}
	return user, nil
}

func (ur *SqlUserRepository) Update(ctx context.Context, input sqlc.UpdateUserParams) (sqlc.User, error) {
	user, err := ur.db.UpdateUser(ctx, input)
	if err != nil {
		return sqlc.User{}, err
	}
	return user, nil
}

func (ur *SqlUserRepository) Delete(ctx context.Context, uuid uuid.UUID) (sqlc.User, error) {
	user, err := ur.db.TrashUser(ctx, uuid)
	if err != nil {
		return sqlc.User{}, err
	}
	return user, nil
}
func (ur *SqlUserRepository) SoftDeleteUser(ctx context.Context, uuid uuid.UUID) (sqlc.User, error) {
	user, err := ur.db.SoftDeleteUser(ctx, uuid)
	if err != nil {
		return sqlc.User{}, err
	}
	return user, nil

}
func (ur *SqlUserRepository) Restore(ctx context.Context, uuid uuid.UUID) (sqlc.User, error) {
	user, err := ur.db.RestoreUser(ctx, uuid)
	if err != nil {
		return sqlc.User{}, err
	}
	return user, nil
}

func (ur *SqlUserRepository) FindByEmail(ctx context.Context, email string) (sqlc.User, error) {
	user, err := ur.db.GetUserByEmail(ctx, email)
	if err != nil {
		return sqlc.User{}, err
	}
	return user, nil
}

func (ur *SqlUserRepository) CountUser(ctx context.Context, search string, deleted bool) (int64, error) {
	count, err := ur.db.CountUser(ctx, sqlc.CountUserParams{
		Search:  &search,
		Deleted: &deleted,
	})
	if err != nil {
		return 0, err
	}
	return count, nil

}

func (ur *SqlUserRepository) UpdatePassword(ctx context.Context, input sqlc.UpdatePasswordParams) (sqlc.User, error) {
	user, err := ur.db.UpdatePassword(ctx, input)
	if err != nil {
		return sqlc.User{}, err
	}
	return user, nil
}
