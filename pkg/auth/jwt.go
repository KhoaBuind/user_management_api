package auth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"time"
	"user_management_api/internal/db/sqlc"
	"user_management_api/internal/utils"
	"user_management_api/pkg/cache"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTService struct {
	cache cache.RedisCacheService
}

type EncryptPayload struct {
	UserUUID string `json:"user_uuid"`
	Email    string `json:"email"`
	Role     int32  `json:"role"`
}

type RefreshTokenPayload struct {
	Token    string    `json:"token"`
	UserUUID string    `json:"user_uuid"`
	ExpireAt time.Time `json:"expire_at"`
	Revoked  bool      `json:"revoked"`
}

const (
	AccessTokenTTL = time.Minute * 15
	RefeshTokenTTL = 7 * 24 * time.Hour
)

var (
	jwtSecret  = []byte(utils.GetEnv("ACCESS_SECRET", "1b1f48865667233cb4cb06633c56bc8eb45f13777e33adaf0bd6a32b7a20ccb7"))
	jwtEncrypt = []byte(utils.GetEnv("JWT_ENCRYPT_KEY", "2af1c4cf1f12e9086a5b308167d51871"))
)

func NewJWTService(cache cache.RedisCacheService) TokenService {
	return &JWTService{
		cache: cache,
	}
}

func (service *JWTService) GenerateAccessToken(user sqlc.User) (string, error) {

	payload := &EncryptPayload{
		UserUUID: user.Uuid.String(),
		Email:    user.Email,
		Role:     user.Level,
	}

	rawData, err := json.Marshal(payload)

	if err != nil {
		return "", err
	}

	encrypted, err := utils.EncryptAES(rawData, jwtEncrypt)
	if err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"data": encrypted,
		"jti":  uuid.NewString(),
		"exp":  time.Now().Add(AccessTokenTTL).Unix(),
		"iat":  time.Now().Unix(),
		"iss":  "auth",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	result, err := token.SignedString(jwtSecret)
	if err != nil {
		panic(err)
	}
	return result, nil
}

func (service *JWTService) ParseAccessToken(accessToken string) (*jwt.Token, jwt.MapClaims, error) {
	token, err := jwt.Parse(accessToken, func(token *jwt.Token) (any, error) {
		return jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return nil, nil, utils.WrapError("Token Invalid", utils.ErrCodeUnauthorized, err)
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, nil, utils.WrapError("Token Invalid", utils.ErrCodeUnauthorized, err)
	}
	return token, claims, nil
}

func (service *JWTService) DecryptAccessToken(accessToken string) (*EncryptPayload, error) {
	_, claims, err := service.ParseAccessToken(accessToken)
	if err != nil {
		return nil, utils.WrapError("Can not par token", utils.ErrCodeUnauthorized, err)
	}

	encryptData, ok := claims["data"].(string)
	if !ok {
		return nil, utils.NewError("Token Invalid", utils.ErrCodeUnauthorized)
	}
	decryptBytes, err := utils.DecryptAES(encryptData, jwtEncrypt)
	if err != nil {
		return nil, utils.WrapError("Can not decode data token", utils.ErrCodeInternal, err)
	}
	var encryptPayload EncryptPayload
	if err := json.Unmarshal(decryptBytes, &encryptPayload); err != nil {
		return nil, utils.WrapError("Invalid data format", utils.ErrCodeInternal, err)
	}
	return &encryptPayload, nil

}

func (service *JWTService) GenerateRefreshToken(user sqlc.User) (RefreshTokenPayload, error) {
	tokenByte := make([]byte, 32)
	if _, err := rand.Read(tokenByte); err != nil {
		return RefreshTokenPayload{}, err
	}
	token := base64.URLEncoding.EncodeToString(tokenByte)
	return RefreshTokenPayload{
		Token:    token,
		UserUUID: user.Uuid.String(),
		ExpireAt: time.Now().Add(RefeshTokenTTL),
		Revoked:  false,
	}, nil
}

func (service *JWTService) StoreFreshToken(refreshToken RefreshTokenPayload) error {
	cacheKey := "refresh_token:" + refreshToken.Token
	if err := service.cache.Set(cacheKey, refreshToken, RefeshTokenTTL); err != nil {
		return err
	}
	userKey := "user_active_refresh:" + refreshToken.UserUUID
	return service.cache.Set(userKey, refreshToken.Token, RefeshTokenTTL)
}

func (service *JWTService) RevokeUserRefreshToken(userUUID string) error {
	userKey := "user_active_refresh:" + userUUID
	var token string
	err := service.cache.Get(userKey, &token)
	if err != nil || token == "" {
		return nil // no active token, nothing to revoke
	}
	if err := service.RevokeRefreshToken(token); err != nil {
		return err
	}
	return service.cache.Clear(userKey)
}

func (service *JWTService) ValidateFreshToken(refreshToken string) (RefreshTokenPayload, error) {
	cacheKey := "refresh_token:" + refreshToken

	var token RefreshTokenPayload
	err := service.cache.Get(cacheKey, &token)
	if err != nil || token.Revoked == true || token.ExpireAt.Before(time.Now()) {
		return RefreshTokenPayload{}, utils.WrapError("Can not get refresh token", utils.ErrCodeInternal, err)
	}

	return token, nil

}

func (service *JWTService) RevokeRefreshToken(refreshToken string) error {
	cacheKey := "refresh_token:" + refreshToken

	var token RefreshTokenPayload
	err := service.cache.Get(cacheKey, &token)
	if err != nil {
		return utils.WrapError("Can not get refresh token", utils.ErrCodeInternal, err)
	}

	token.Revoked = true

	return service.cache.Set(cacheKey, token, time.Until(token.ExpireAt))
}
