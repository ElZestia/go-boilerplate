package bootstrap

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/pengepulls/celestci-marshall/internal/shared/application/ports"
	"github.com/pengepulls/celestci-marshall/internal/shared/config"
	"github.com/pengepulls/celestci-marshall/internal/shared/database"
	"github.com/redis/go-redis/v9"
)

func initDatabase(cfg *config.Config, logger ports.Logger) (*sqlx.DB, error) {
	logger.Info(context.Background(), "Connecting to PostgreSQL...")
	db, err := database.NewPostgresDB(&cfg.Database, &cfg.OTel)
	if err != nil {
		return nil, err
	}
	logger.Info(context.Background(), "PostgreSQL connected")
	return db, nil
}

func initRedis(cfg *config.Config, logger ports.Logger) (*redis.Client, error) {
	logger.Info(context.Background(), "Connecting to Redis...")
	client, err := database.NewRedisClient(&cfg.Redis, &cfg.OTel)
	if err != nil {
		return nil, err
	}
	logger.Info(context.Background(), "Redis connected")
	return client, nil
}
