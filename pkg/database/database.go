package database

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mexxxxx123/fin_manager_fullstack/config"
	"github.com/rs/zerolog"
)

func CreateDbPool(config *config.DatabaseConfig, logger *zerolog.Logger) *pgxpool.Pool {
	dbpool, err := pgxpool.New(context.Background(), config.Url)
	if err != nil {
		logger.Error().Msg("Не удалось подключиться к базе данных")
		panic(err)
	}
	logger.Info().Msg("Подключились к базе данных")
	return dbpool
}
