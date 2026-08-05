package database

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mexxxxx123/fin_manager_fullstack/configs"
	"github.com/rs/zerolog"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Db struct {
	*gorm.DB
}

func NewDb(conf *configs.Config) *Db {

	db, err := gorm.Open(postgres.Open(conf.Db.Dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	return &Db{db}
}

func CreateDbPool(config *configs.DatabaseConfig, logger *zerolog.Logger) *pgxpool.Pool {
	dbpool, err := pgxpool.New(context.Background(), config.Url)
	if err != nil {
		logger.Error().Msg("Не удалось подключиться к базе данных")
		panic(err)
	}
	logger.Info().Msg("Подключились к базе данных")
	return dbpool
}
