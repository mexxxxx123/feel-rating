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

func (repo *CardRepository) GetAllCards() ([]Card, error) {
	var cards []Card

	result := repo.Database.
		Preload("Author").
		Preload("Tags").
		Order("created_at DESC").
		Find(&cards)

	if result.Error != nil {
		repo.Logger.Error().Err(result.Error).Msg("Error retrieving cards in repo")
		return nil, result.Error
	}
	return cards, nil
}

func (repo *CardRepository) GetCardByID(id uint) (*Card, error) {
	var card Card

	result := repo.Database.
		Preload("Author").
		Preload("Tags").
		First(&card, id)

	if result.Error != nil {
		repo.Logger.Error().Err(result.Error).Msgf("Error retrieving card with ID %d in repo", id)
		return nil, result.Error
	}
	return &card, nil
}
