package main

import (
	"path/filepath"
	"user_management_api/internal/app"
	"user_management_api/internal/config"
	"user_management_api/internal/utils"
	"user_management_api/pkg/logger"

	"github.com/joho/godotenv"
)

func main() {

	dir := utils.GetWorkingDir()

	logFile := filepath.Join(dir, "internal/logs/app.log")
	logger.InitLogger(logger.LoggerConfig{
		Level:      "info",
		Filename:   logFile,
		MaxSize:    500,
		MaxBackups: 3,
		MaxAge:     28,
		Compress:   true,
		IsDevelop:  utils.GetEnv("APP_ENV", "development"),
	})

	if err := godotenv.Load(filepath.Join(dir, ".env")); err != nil {
		logger.Log.Warn().Msg("⚠️ No have .env file")
	} else {
		logger.Log.Info().Msg("✅ Loading success")
	}
	//Initialize configs
	cfg := config.NewConfig()

	//Initialize application
	application, err := app.NewApplication(cfg)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("Fail to create application")
	}

	//start server
	if err := application.Run(); err != nil {
		logger.Log.Fatal().Err(err).Msg("Fail to run application")
	}
}
