package card

import (
	"github.com/mexxxxx123/fin_manager_fullstack/pkg/database"
	"github.com/rs/zerolog"
)

type CardRepository struct {
	Database *database.Db
	Logger   *zerolog.Logger
}

func NewCardRepository(database *database.Db, logger *zerolog.Logger) *CardRepository {
	return &CardRepository{
		Database: database,
		Logger:   logger,
	}
}

func (repo *CardRepository) create(card *Card) (*Card, error) {
	result := repo.Database.DB.Create(card)
	if result.Error != nil {
		repo.Logger.Error().Err(result.Error).Msg("Error creating card in repo")
		return nil, result.Error
	}
	repo.Logger.Info().Msg("Card created successfully in repo")
	return card, nil
}
