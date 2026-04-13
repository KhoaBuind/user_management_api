package v1service

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"user_management_api/internal/db/sqlc"
	"user_management_api/internal/repository"
	"user_management_api/internal/utils"
	"user_management_api/pkg/cache"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	repo  repository.UserRepository
	cache cache.RedisCacheService
}

func NewUserService(repo repository.UserRepository, redisClient *redis.Client) UserService {
	return &userService{
		repo:  repo,
		cache: cache.NewRedisCacheService(redisClient),
	}
}

func (us *userService) GetAllUsers(ctx *gin.Context, search string, deleted bool, orderBy, sort string, page, limit int32) ([]sqlc.User, int32, error) {

	context := ctx.Request.Context()
	if page == 0 {
		page = 1
	}

	if limit == 0 {
		limitInt := utils.GetIntEnv("LIMIT_ITEM_PER_PAGE", 10)
		limit = int32(limitInt)
	}

	offest := (page - 1) * limit

	//Get Cache Data
	cacheKey := us.generateCacheKey(search, deleted, orderBy, sort, page, limit)
	var cacheData struct {
		Users []sqlc.User `json:"users"`
		Total int32       `json:"total"`
	}
	if err := us.cache.Get(cacheKey, &cacheData); err == nil && cacheData.Users != nil {
		return cacheData.Users, cacheData.Total, nil
	}
	user, err := us.repo.GetAll(context, search, deleted, orderBy, sort, offest, limit)
	if err != nil {
		return []sqlc.User{}, 0, utils.WrapError("Fail to fetch user", utils.ErrCodeInternal, err)
	}

	total, err := us.repo.CountUser(context, search, deleted)
	if err != nil {
		return []sqlc.User{}, 0, utils.WrapError("Fail to count user", utils.ErrCodeInternal, err)
	}
	//Set Cache
	cacheData = struct {
		Users []sqlc.User `json:"users"`
		Total int32       `json:"total"`
	}{
		Users: user,
		Total: int32(total),
	}

	err = us.cache.Set(cacheKey, cacheData, 5*time.Minute)
	if err != nil {
		return nil, 0, err
	}
	return user, int32(total), nil
}

func (us *userService) CreateUser(ctx *gin.Context, input sqlc.CreateUserParams) (sqlc.User, error) {
	context := ctx.Request.Context()
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return sqlc.User{}, utils.WrapError("Fail to hash password", utils.ErrCodeInternal, err)
	}

	input.Email = utils.NormalizeString(input.Email)
	input.Password = string(hashPassword)

	user, err := us.repo.Create(context, input)
	if err != nil {

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return sqlc.User{}, utils.NewError("Email Already Exits", utils.ErrCodeConflict)
		}
		return sqlc.User{}, utils.WrapError("Fail to create new users", utils.ErrCodeInternal, err)
	}
	if err := us.cache.Clear("users:*"); err != nil {
		log.Printf("Fail to clear users cache: %v", err)
	}
	return user, nil
}

func (us *userService) GetUserByUUID(ctx *gin.Context, uuid uuid.UUID) (sqlc.User, error) {
	context := ctx.Request.Context()
	user, err := us.repo.FindByUUID(context, uuid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, utils.NewError("User Not Found", utils.ErrCodeNotFound)
		}
		return sqlc.User{}, utils.NewError("Fail to get an user", utils.ErrCodeNotFound)
	}
	return user, nil
}

func (us *userService) UpdateUser(ctx *gin.Context, input sqlc.UpdateUserParams) (sqlc.User, error) {
	context := ctx.Request.Context()

	if input.Password != nil && *input.Password != "" {
		hashPassword, err := bcrypt.GenerateFromPassword([]byte(*input.Password), bcrypt.DefaultCost)
		if err != nil {
			return sqlc.User{}, utils.WrapError("Fail to hash password", utils.ErrCodeInternal, err)
		}
		hash := string(hashPassword)
		input.Password = &hash
	}
	updatedUser, err := us.repo.Update(context, input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, utils.NewError("User Not Found", utils.ErrCodeNotFound)
		}
		return sqlc.User{}, utils.WrapError("Fail to update users", utils.ErrCodeInternal, err)
	}

	return updatedUser, nil

}

func (us *userService) DeleteUser(ctx *gin.Context, uuid uuid.UUID) error {
	context := ctx.Request.Context()
	_, err := us.repo.Delete(context, uuid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return utils.NewError("User Not Found", utils.ErrCodeNotFound)
		}
		return utils.WrapError("Fail to delete users", utils.ErrCodeInternal, err)
	}

	return nil

}

func (us *userService) SoftDeleteUser(ctx *gin.Context, uuid uuid.UUID) (sqlc.User, error) {
	context := ctx.Request.Context()
	SoftDelete, err := us.repo.SoftDeleteUser(context, uuid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, utils.NewError("User Not Found", utils.ErrCodeNotFound)
		}
		return sqlc.User{}, utils.WrapError("Fail to delete users", utils.ErrCodeInternal, err)
	}
	return SoftDelete, nil
}

func (us *userService) RestoreUser(ctx *gin.Context, uuid uuid.UUID) (sqlc.User, error) {
	context := ctx.Request.Context()
	user, err := us.repo.Restore(context, uuid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, utils.NewError("User Not Found", utils.ErrCodeNotFound)
		}
		return sqlc.User{}, utils.WrapError("Fail to delete users", utils.ErrCodeInternal, err)
	}
	return user, nil
}

func (us *userService) generateCacheKey(search string, deleted bool, orderBy, sort string, page, limit int32) string {
	search = strings.TrimSpace(search)
	if search == "" {
		search = "none"
	}
	orderBy = strings.TrimSpace(orderBy)
	if orderBy == "" {
		orderBy = "created_at"
	}
	sort = strings.ToLower(strings.TrimSpace(sort))
	if sort == "" {
		sort = "DESC"
	}

	return fmt.Sprintf("users:%s:%t:%s:%s:%d:%d", search, deleted, orderBy, sort, page, limit)
}
