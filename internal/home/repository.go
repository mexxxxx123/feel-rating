package home

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

type Repository struct {
	DbPool *pgxpool.Pool
	Logger *zerolog.Logger
}

func NewRepository(dbpool *pgxpool.Pool, logger *zerolog.Logger) *Repository {
	repo := Repository{
		DbPool: dbpool,

		Logger: logger,
	}
	return &repo
}
