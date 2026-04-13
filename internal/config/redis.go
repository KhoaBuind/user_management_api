package config

import (
	"context"
	"strconv"
	"time"
	"user_management_api/internal/utils"
	"user_management_api/pkg/logger"

	"github.com/redis/go-redis/v9"
)

type RedisConfig struct {
	Host     string `json:"host" binding:"required"`
	Port     int    `json:"port" binding:"required"`
	Password string `json:"password" binding:"required"`
	DB       int    `json:"db" binding:"required"`
}

func NewRedisClient() *redis.Client {
	cfg := RedisConfig{
		Host: utils.GetEnv("REDIS_HOST", "127.0.0.1"),
		Port: utils.GetIntEnv("REDIS_PORT", 6379),
		DB:   utils.GetIntEnv("REDIS_DB", 0),
	}

	client := redis.NewClient(&redis.Options{
		Addr: cfg.Host + ":" + strconv.Itoa(cfg.Port),
		DB:   cfg.DB,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := client.Ping(ctx).Result()
	if err != nil {
		//err := client.Close()
		//if err != nil {
		//	return nil
		//}
		logger.Log.Warn().Err(err).Msg("❌Fail to connect redis!")
		return nil
	}

	logger.Log.Info().Msg("🍻Success connect to redis")
	return client

}
