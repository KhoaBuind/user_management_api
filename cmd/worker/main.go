package main

import (
	"context"
	"encoding/json"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	"user_management_api/internal/config"
	"user_management_api/internal/utils"
	"user_management_api/pkg/logger"
	"user_management_api/pkg/mail"
	"user_management_api/pkg/rabbitmq"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
)

type Worker struct {
	rabbitmqService rabbitmq.RabbitMQService
	mailService     mail.EmailServiceProvider
	cfg             *config.Config
	logger          *zerolog.Logger
}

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
		logger.Log.Warn().Msg("⚠️  No have .env file")
	} else {
		logger.Log.Info().Msg("✅ Loading worker success")
	}
	//Initialize configs
	cfg := config.NewConfig()

	worker := NewWorker(cfg)
	if worker == nil {
		logger.Log.Fatal().Msg("Worker initialize fail")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		if err := worker.Start(ctx); err != nil && err != context.Canceled {
			logger.Log.Error().Err(err).Msg("Worker start fail")
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	if err := worker.Shutdown(shutdownCtx); err != nil {
		logger.Log.Error().Err(err).Msg("Shutdown worker fail")
	}
	wg.Wait()

	logger.Log.Info().Msg("Received signal, shutting down.....")
}

func NewWorker(cfg *config.Config) *Worker {
	logger := utils.NewLoggerWithPath("worker.log", "info")
	rabbitMQ, err := rabbitmq.NewRabbitMQService(utils.GetEnv("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/"), logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to create rabbitmq service")
	}

	mailLogger := utils.NewLoggerWithPath("mail.log", "info")
	factory, err := mail.NewProviderFactory(mail.ProviderGmail)
	if err != nil {
		mailLogger.Error().Err(err).Msg("Provider factory fail")
		return nil
	}
	mailService, err := mail.NewMailService(cfg, mailLogger, factory)
	if err != nil {
		mailLogger.Error().Err(err).Msg("MailService initialize fail")
		return nil
	}

	return &Worker{
		rabbitmqService: rabbitMQ,
		mailService:     mailService,
		cfg:             cfg,
		logger:          logger,
	}
}

func (w *Worker) Start(ctx context.Context) error {
	const EMAIL_QUEUE = "auth_email_queue"

	handler := func(body []byte) error {
		w.logger.Debug().Msgf("Received body: %s", string(body))
		var email mail.Email
		if err := json.Unmarshal(body, &email); err != nil {
			w.logger.Error().Err(err).Msg("Failed to unmarshal email message")
			return utils.NewError("Failed to unmarshal email message", utils.ErrCodeInternal)
		}
		if err := w.mailService.SendMail(ctx, &email); err != nil {
			return utils.NewError("Unable to forgot password reset", utils.ErrCodeInternal)
		}
		w.logger.Info().Msgf("Email sent successfully %v", email.To)
		return nil
	}

	if err := w.rabbitmqService.Consume(ctx, EMAIL_QUEUE, handler); err != nil {
		w.logger.Error().Err(err).Msg("Failed to consume email queue")
		return err
	}
	w.logger.Info().Msg("Worker started")
	<-ctx.Done()
	w.logger.Info().Msg("Worker stopped consumer")

	return ctx.Err()
}

func (w *Worker) Shutdown(ctx context.Context) error {
	w.logger.Info().Msg("Worker shutting down")
	if err := w.rabbitmqService.Close(); err != nil {
		w.logger.Error().Err(err).Msg("Failed to close rabbitmq service")
		return err
	}
	w.logger.Info().Msg("RabbitMQ shutdown success")

	select {
	case <-ctx.Done():
		if ctx.Err() == context.DeadlineExceeded {
			w.logger.Warn().Msg("Shutdown timed out")
			return ctx.Err()
		}
	default:
	}
	w.logger.Warn().Msg("Worker Shutting down completely")

	return nil

}
