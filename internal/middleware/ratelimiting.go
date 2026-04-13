package middleware

import (
	"net/http"
	"sync"
	"time"
	"user_management_api/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"golang.org/x/time/rate"
)

type Client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	mutex   = sync.Mutex{}
	clients = make(map[string]*Client)
)

func getClientIP(c *gin.Context) string {
	clientIP := c.ClientIP()
	if clientIP == "" {
		clientIP = c.Request.RemoteAddr
	}
	return clientIP
}

func CleanUpClient() {
	for {
		time.Sleep(time.Minute)
		mutex.Lock()
		for ip, client := range clients {
			if time.Since(client.lastSeen) > 3*time.Minute {
				delete(clients, ip)
			}
		}
		mutex.Unlock()
	}
}

func getRateLimiter(ip string) *rate.Limiter {
	mutex.Lock()
	defer mutex.Unlock()
	client, exits := clients[ip]
	if !exits {
		burst := utils.GetIntEnv("RATE_LIMITER_REQUEST_BURST", 10)
		requestSec := utils.GetIntEnv("RATE_LIMITER_REQUEST_SEC", 5)

		limiter := rate.NewLimiter(rate.Limit(requestSec), burst)
		newClient := &Client{limiter, time.Now()}
		clients[ip] = newClient
		return limiter
	}
	client.lastSeen = time.Now()
	return client.limiter
}

func RateLimitingMiddleware(rateLimiterLoger *zerolog.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ip := getClientIP(ctx)
		limiter := getRateLimiter(ip)
		if !limiter.Allow() {
			if shouldLogRateLimit(ip) {
				rateLimiterLoger.Warn().
					Str("Method", ctx.Request.Method).
					Str("user_agent", ctx.Request.UserAgent()).
					Str("path", ctx.Request.URL.Path).
					Str("referer", ctx.Request.Referer()).
					Str("protocol", ctx.Request.Proto).
					Str("client_ip", ip).Msg("Rate limited")
			}
			ctx.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":   "Too many requests",
				"message": "Rate limited",
			})
		}
		ctx.Next()
	}
}

var rateLimiteLogCache = sync.Map{}

const RATE_LIMIT_TTL = 3 * time.Second

func shouldLogRateLimit(ip string) bool {
	now := time.Now()
	value, ok := rateLimiteLogCache.Load(ip)
	if ok {
		if t, ok := value.(time.Time); ok && now.Sub(t) < RATE_LIMIT_TTL {
			return false
		}
	}
	rateLimiteLogCache.Store(ip, now)
	return true
}
