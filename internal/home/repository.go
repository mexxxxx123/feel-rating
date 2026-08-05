package home

import (
	"github.com/mexxxxx123/fin_manager_fullstack/pkg/database"
	"github.com/rs/zerolog"
)

type HomeRepository struct {
	Database *database.Db
	Logger   *zerolog.Logger
}

func NewHomeRepository(database *database.Db, logger *zerolog.Logger) *HomeRepository {
	repo := HomeRepository{
		Database: database,
		Logger:   logger,
	}
	return &repo
}
