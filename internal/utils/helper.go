package utils

import (
	"crypto/rand"
	"encoding/base64"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"user_management_api/pkg/logger"

	"github.com/rs/zerolog"
)

func GetEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func GetIntEnv(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	intVal, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}

	return intVal
}

func NewLoggerWithPath(fileName string, level string) *zerolog.Logger {
	dir := GetWorkingDir()
	path := filepath.Join(dir, "internal/logs", fileName)

	config := logger.LoggerConfig{
		Level:      level,
		Filename:   path,
		MaxSize:    500,
		MaxBackups: 3,
		MaxAge:     28, //days
		Compress:   true,
		IsDevelop:  GetEnv("APP_ENV", "development"),
	}
	return logger.NewLogger(config)
}

func GetWorkingDir() string {
	dir, err := os.Getwd()
	if err != nil {
		log.Fatalln(err)
	}
	return dir
}

func GenerateString(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

func SentizeRequestBody(data map[string]any, sensitiveKey []string) map[string]any {
	sentized := make(map[string]any)
	for key, val := range data {
		lowerKey := strings.ToLower(key)
		shouldMaskKey := false
		for _, key := range sensitiveKey {
			if key == lowerKey {
				shouldMaskKey = true
				break
			}
		}

		if shouldMaskKey {
			sentized[key] = "*****"
		} else {
			switch v := val.(type) {
			case map[string]any:
				sentized[key] = SentizeRequestBody(v, sensitiveKey)
			case []any:
				var sentizeSlice []any
				for _, item := range v {
					if m, ok := item.(map[string]any); ok {
						sentizeSlice = append(sentizeSlice, SentizeRequestBody(m, sensitiveKey))
					} else {
						sentizeSlice = append(sentizeSlice, item)
					}
				}
				sentized[key] = sentizeSlice
			default:
				sentized[key] = val
			}
		}
	}
	return sentized
}
