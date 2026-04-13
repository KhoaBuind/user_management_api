package db

import (
	"context"
	"fmt"
	"time"
	"user_management_api/internal/config"
	"user_management_api/internal/db/sqlc"
	"user_management_api/internal/utils"
	"user_management_api/pkg/logger"
	"user_management_api/pkg/pgx"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/tracelog"
	_ "github.com/lib/pq"
)

//var DB *sql.DB

// Connect with gorm
//func InitDB() error {
//	connStr := config.NewConfig().DNS()
//
//	var err error
//	DB, err := sql.Open("postgres", connStr)
//	if err != nil {
//		log.Fatal("unable to use data source name", err)
//	}
//
//	DB.SetConnMaxLifetime(30 * time.Minute)
//	DB.SetMaxIdleConns(3)
//	DB.SetMaxOpenConns(3)
//
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//	if err := DB.PingContext(ctx); err != nil {
//		DB.Close()
//		return fmt.Errorf("could not connect to database: %w", err)
//	}
//
//	return nil
//}

var DB sqlc.Querier
var DBPool *pgxpool.Pool

func InitDB() error {
	connStr := config.NewConfig().DNS()
	conf, err := pgxpool.ParseConfig(connStr)
	if err != nil {

		return fmt.Errorf("Error parse config: %v", err)
	}

	sqlLogger := utils.NewLoggerWithPath("sql.log", "info")

	conf.ConnConfig.Tracer = &tracelog.TraceLog{
		Logger: &pgx.PgxZerologTracer{
			Logger:         *sqlLogger,
			SlowQueryLimit: 500 * time.Millisecond,
		},
		LogLevel: tracelog.LogLevelDebug,
	}
	conf.MaxConns = 10
	conf.MinConns = 5
	conf.MaxConnLifetime = 30 * time.Minute
	conf.MaxConnIdleTime = 5 * time.Minute
	conf.HealthCheckPeriod = 1 * time.Minute

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	DBPool, err = pgxpool.NewWithConfig(ctx, conf)
	if err != nil {
		return fmt.Errorf("Error connecting to database: %v", err)
	}
	if err := DBPool.Ping(ctx); err != nil {
		return fmt.Errorf("Error pinging database: %v", err)
	}

	DB = sqlc.New(DBPool)
	logger.Log.Info().Msg("🍻Connection Database Success")

	return nil
}
