package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"user_management_api/internal/config"
	"user_management_api/internal/db"
	"user_management_api/internal/db/sqlc"
	"user_management_api/internal/routes"
	"user_management_api/internal/utils"
	"user_management_api/internal/validation"
	"user_management_api/pkg/auth"
	"user_management_api/pkg/cache"
	"user_management_api/pkg/mail"
	"user_management_api/pkg/rabbitmq"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type Module interface {
	Routes() routes.Router
}
type Application struct {
	config *config.Config
	router *gin.Engine
	module []Module
}

type ModuleContext struct {
	DB    sqlc.Querier
	Redis *redis.Client
}

func NewApplication(cfg *config.Config) (*Application, error) {

	if err := validation.InitValidator(); err != nil {

		log.Fatalf("Validator init fail %v", err)
		return nil, err
	}

	loadDB()

	gin.SetMode(gin.DebugMode)
	r := gin.New()

	//r := gin.Default()

	redisClient := config.NewRedisClient()
	cacheRedisService := cache.NewRedisCacheService(redisClient)
	tokenService := auth.NewJWTService(cacheRedisService)

	mailLogger := utils.NewLoggerWithPath("mail.log", "info")
	factory, err := mail.NewProviderFactory(mail.ProviderGmail)
	if err != nil {
		mailLogger.Error().Err(err).Msg("Provider factory fail")
		return nil, err
	}
	mailService, err := mail.NewMailService(cfg, mailLogger, factory)
	if err != nil {
		mailLogger.Error().Err(err).Msg("MailService initialize fail")
		return nil, err
	}
	ctx := &ModuleContext{
		DB:    db.DB,
		Redis: redisClient,
	}

	rabbitmqLogger := utils.NewLoggerWithPath("worker.log", "info")
	rabbitmqService, _ := rabbitmq.NewRabbitMQService(utils.GetEnv("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/"), rabbitmqLogger)

	modules := []Module{
		NewUserModule(ctx),
		NewAuthModule(ctx, tokenService, cacheRedisService, mailService, rabbitmqService),
	}

	routes.RegisterRoutes(r, tokenService, cacheRedisService, getModules(modules)...)

	return &Application{
		router: r,
		config: cfg,
		module: modules,
	}, nil
}

func (app *Application) Run() error {
	srv := &http.Server{
		Addr:    app.config.ServerAddress,
		Handler: app.router,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	go func() {
		log.Println("Start server .....")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Fail to start server: %s\n", err)
		}
	}()

	<-quit
	log.Println("⚠️ Shutdown Server ...")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server force to Shutdown: %v", err)
	}

	log.Println("Server exiting gracefully")
	return nil
}

func getModules(module []Module) []routes.Router {
	routesList := make([]routes.Router, len(module))
	for i, m := range module {
		routesList[i] = m.Routes()
	}
	return routesList
}

func loadDB() {
	if err := db.InitDB(); err != nil {
		log.Fatalf("Error initializing DB %v", err)
	}
}
