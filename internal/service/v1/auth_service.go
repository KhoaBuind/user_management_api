package v1service

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"user_management_api/internal/db/sqlc"
	"user_management_api/internal/repository"
	"user_management_api/internal/utils"
	"user_management_api/pkg/auth"
	"user_management_api/pkg/cache"
	"user_management_api/pkg/logger"
	"user_management_api/pkg/mail"
	"user_management_api/pkg/rabbitmq"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/time/rate"
)

type authService struct {
	userRepository repository.UserRepository
	tokenService   auth.TokenService
	cacheService   cache.RedisCacheService
	mailService    mail.EmailServiceProvider
	rabbitmq       rabbitmq.RabbitMQService
}

type LoginAttempt struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	mutex            = sync.Mutex{}
	clients          = make(map[string]*LoginAttempt)
	LoginAttemptTTL  = time.Minute * 5
	MaxLoginAttempts = 5
)

func NewAuthService(repo repository.UserRepository, tokenService auth.TokenService, cacheService cache.RedisCacheService, mailService mail.EmailServiceProvider, rabbitmqService rabbitmq.RabbitMQService) AuthService {
	return &authService{
		userRepository: repo,
		tokenService:   tokenService,
		cacheService:   cacheService,
		mailService:    mailService,
		rabbitmq:       rabbitmqService,
	}
}

func (as *authService) getClientIP(c *gin.Context) string {
	clientIP := c.ClientIP()
	if clientIP == "" {
		clientIP = c.Request.RemoteAddr
	}
	return clientIP
}

func (as *authService) CleanUpClient(ip string) {
	mutex.Lock()
	defer mutex.Unlock()
	delete(clients, ip)
}

func (as *authService) getLoginAttempt(ip string) *rate.Limiter {
	mutex.Lock()
	defer mutex.Unlock()
	client, exits := clients[ip]
	if !exits {

		limiter := rate.NewLimiter(rate.Limit(float32(MaxLoginAttempts)/float32(LoginAttemptTTL.Seconds())), MaxLoginAttempts)
		newClient := &LoginAttempt{limiter, time.Now()}
		clients[ip] = newClient
		return limiter
	}
	client.lastSeen = time.Now()
	return client.limiter
}

func (as *authService) checkLoginAttempt(ip string) error {
	limiter := as.getLoginAttempt(ip)

	if !limiter.Allow() {
		return utils.NewError("Too many login attempts, Plz retry again later", utils.ErrCodeTooMayRequest)
	}
	return nil
}

func (as *authService) Login(ctx *gin.Context, email, password string) (string, string, error) {
	context := ctx.Request.Context()
	ip := as.getClientIP(ctx)

	err := as.checkLoginAttempt(ip)
	if err != nil {
		return "", "", err
	}

	email = utils.NormalizeString(email)
	user, err := as.userRepository.FindByEmail(context, email)
	if err != nil {
		as.getLoginAttempt(ip)
		return "", "", utils.NewError("Invalid email or password", utils.ErrCodeUnauthorized)
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		as.getLoginAttempt(ip)
		return "", "", utils.NewError("Invalid email or password", utils.ErrCodeUnauthorized)
	}
	if err := as.tokenService.RevokeUserRefreshToken(user.Uuid.String()); err != nil {
		return "", "", utils.WrapError("Unable to revoke old refresh token", utils.ErrCodeInternal, err)
	}

	accessToken, err := as.tokenService.GenerateAccessToken(user)
	if err != nil {
		return "", "", utils.WrapError("Unable to create access token", utils.ErrCodeInternal, err)
	}

	refreshToken, err := as.tokenService.GenerateRefreshToken(user)
	if err != nil {
		return "", "", utils.WrapError("Unable to create refresh token", utils.ErrCodeInternal, err)
	}
	if err := as.tokenService.StoreFreshToken(refreshToken); err != nil {
		return "", "", utils.WrapError("Unable to store refresh token", utils.ErrCodeInternal, err)
	}

	as.CleanUpClient(ip)
	return accessToken, refreshToken.Token, nil
}
func (as *authService) Logout(ctx *gin.Context, refreshToken string) error {

	authHeader := ctx.GetHeader("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		return utils.NewError("Missing Authorization hear", utils.ErrCodeUnauthorized)
	}
	accessToken := strings.TrimPrefix(authHeader, "Bearer ")
	_, claims, err := as.tokenService.ParseAccessToken(accessToken)

	if err != nil {
		return utils.NewError("Invalid access token", utils.ErrCodeUnauthorized)
	}

	if jti, ok := claims["jti"].(string); ok {
		expUnix, _ := claims["exp"].(float64)
		exp := time.Unix(int64(expUnix), 0)
		key := "blacklist:" + jti
		ttl := time.Until(exp)
		err := as.cacheService.Set(key, "revoked", ttl)
		if err != nil {
			return err
		}
	}

	_, err = as.tokenService.ValidateFreshToken(refreshToken)
	if err != nil {
		return utils.NewError("Invalid access token", utils.ErrCodeUnauthorized)
	}

	if err := as.tokenService.RevokeRefreshToken(refreshToken); err != nil {
		return utils.NewError("Invalid access token", utils.ErrCodeUnauthorized)
	}

	return nil
}
func (as *authService) RefreshToken(ctx *gin.Context, refreshToken string) (string, string, error) {
	context := ctx.Request.Context()

	token, err := as.tokenService.ValidateFreshToken(refreshToken)
	if err != nil {
		return "", "", utils.NewError("Invalid refresh token", utils.ErrCodeUnauthorized)
	}

	userUuid, _ := uuid.Parse(token.UserUUID)

	user, err := as.userRepository.FindByUUID(context, userUuid)
	if err != nil {
		return "", "", utils.NewError("User not found", utils.ErrCodeUnauthorized)
	}

	accessToken, err := as.tokenService.GenerateAccessToken(user)
	if err != nil {
		return "", "", utils.WrapError("Unable to create access token", utils.ErrCodeInternal, err)
	}

	refreshTokenNew, err := as.tokenService.GenerateRefreshToken(user)
	if err != nil {
		return "", "", utils.WrapError("Unable to create refresh token", utils.ErrCodeInternal, err)
	}

	if err := as.tokenService.RevokeRefreshToken(refreshToken); err != nil {
		return "", "", utils.WrapError("Unable to revoke refresh token", utils.ErrCodeInternal, err)
	}

	if err := as.tokenService.StoreFreshToken(refreshTokenNew); err != nil {
		return "", "", utils.WrapError("Unable to store refresh token", utils.ErrCodeInternal, err)
	}

	return accessToken, refreshTokenNew.Token, nil
}
func (as *authService) ForgotPassword(ctx *gin.Context, email string) error {
	context := ctx.Request.Context()

	rateLimitKey := fmt.Sprintf("reset:ratelimit:%s", email)
	if exits, err := as.cacheService.Exits(rateLimitKey); err == nil && exits {
		return utils.NewError("Unable to forgot password reset", utils.ErrCodeTooMayRequest)
	}
	email = utils.NormalizeString(email)

	user, err := as.userRepository.FindByEmail(context, email)
	if err != nil {
		return utils.NewError("Email Not Found", utils.ErrCodeNotFound)
	}
	randomCode, err := utils.GenerateString(12)
	if err != nil {
		return utils.NewError("Error generating random code", utils.ErrCodeInternal)
	}

	err = as.cacheService.Set("reset:"+randomCode, user.Uuid, time.Hour)
	if err != nil {
		return utils.NewError("Unable to forgot password reset", utils.ErrCodeInternal)
	}

	if err := as.cacheService.Set(rateLimitKey, 1, 5*time.Minute); err != nil {
		return utils.NewError("Unable to set rate limit", utils.ErrCodeInternal)
	}

	resetLink := fmt.Sprintf("http://acb.com/view-to-reset-pasword?code=%s", randomCode)

	htmlBody, err := mail.RenderTemplate("forgot_password.html", map[string]interface{}{
		"name":       user.Fullname,
		"reset_link": resetLink,
	})
	if err != nil {
		return utils.WrapError("Unable to render email template", utils.ErrCodeInternal, err)
	}

	mailContent := &mail.Email{
		To:       []mail.Address{{Email: email}},
		Subject:  "Password Reset",
		HTMLBody: htmlBody,
	}

	//send to queue
	if err := as.rabbitmq.Publish(ctx, "auth_email_queue", mailContent); err != nil {
		return utils.NewError("Unable to send email", utils.ErrCodeInternal)
	}

	//if err := as.mailService.SendMail(context, mailContent); err != nil {
	//	return utils.NewError("Unable to forgot password reset", utils.ErrCodeInternal)
	//}

	logger.Log.Info().Msgf("Reset Link: %s", resetLink)
	return nil
}

func (as *authService) ResetPassword(ctx *gin.Context, code, password string) error {
	context := ctx.Request.Context()
	var userUuidString string
	err := as.cacheService.Get("reset:"+code, &userUuidString)
	logger.Log.Debug().Msgf("Reset Password: %s", userUuidString)
	logger.Log.Info().Msgf("Code: %s", userUuidString)
	if err == redis.Nil || userUuidString == "" {
		return utils.NewError("Invalid or expired code", utils.ErrCodeNotFound)
	}

	if err != nil {
		return utils.NewError("Fail to get reset code", utils.ErrCodeInternal)
	}

	userUuid, err := uuid.Parse(userUuidString)
	if err != nil {
		return utils.WrapError("Invalid user uuid", utils.ErrCodeInternal, err)
	}

	hashPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return utils.WrapError("Error generating password hash", utils.ErrCodeInternal, err)
	}

	input := sqlc.UpdatePasswordParams{
		Password: string(hashPassword),
		Uuid:     userUuid,
	}

	_, err = as.userRepository.UpdatePassword(context, input)
	if err != nil {
		return utils.NewError("Unable to update password", utils.ErrCodeInternal)
	}

	err = as.cacheService.Clear("reset:" + code)
	if err != nil {
		return err
	}
	return nil
}
