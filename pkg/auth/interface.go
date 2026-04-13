package auth

import (
	"user_management_api/internal/db/sqlc"

	"github.com/golang-jwt/jwt/v5"
)

type TokenService interface {
	GenerateAccessToken(user sqlc.User) (string, error)
	GenerateRefreshToken(user sqlc.User) (RefreshTokenPayload, error)
	ParseAccessToken(accessToken string) (*jwt.Token, jwt.MapClaims, error)
	DecryptAccessToken(accessToken string) (*EncryptPayload, error)
	StoreFreshToken(refreshToken RefreshTokenPayload) error
	ValidateFreshToken(refreshToken string) (RefreshTokenPayload, error)
	RevokeRefreshToken(refreshToken string) error
	RevokeUserRefreshToken(userUUID string) error
}
