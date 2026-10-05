package card

import (
	"fmt"
	"strings"

	"github.com/rs/zerolog"
)

type CardService struct {
	Repository *CardRepository
	Logger     *zerolog.Logger
}

func NewCardService(repository *CardRepository, logger *zerolog.Logger) *CardService {
	return &CardService{
		Repository: repository,
		Logger:     logger,
	}
}

func (s *CardService) createCard(deps CardCreateParams) (*Card, error) {

	tags := parseTags(deps.Tags)

	card := &Card{
		AuthorID:    deps.AuthorID,
		ImageURL:    deps.ImageURL,
		Title:       deps.Title,
		Description: deps.Description,
		Tags:        tags,
		Ratings: []Rating{{
			UserID: deps.AuthorID,
			Value:  deps.Rating,
		},
		},
	}

	s.Logger.Info().Msg("Card created successfully in service , pass to repo")
	return s.Repository.create(card)
}

func parseTags(tagsString string) []Tag {
	var tags []Tag
	tagNames := strings.Split(tagsString, ",")
	tags = make([]Tag, 0, len(tagNames))
	seenTags := make(map[string]struct{})
	for _, tagName := range tagNames {
		tagNameLower := strings.ToLower(strings.TrimSpace(tagName))

		if tagNameLower == "" {
			continue
		}

		if _, exists := seenTags[tagNameLower]; exists {
			continue
		}
		seenTags[tagNameLower] = struct{}{}
		tags = append(tags, Tag{Name: tagNameLower})
	}
	return tags
}

func (s *CardService) GetAllCards(sortMode SortMode) ([]Card, error) {
	return s.Repository.GetAllCards(sortMode)
}

func (s *CardService) GetCardByID(id string) (*Card, error) {
	// Convert the string ID to uint
	var cardID uint
	_, err := fmt.Sscanf(id, "%d", &cardID)
	if err != nil {
		s.Logger.Error().Err(err).Msgf("Invalid card ID format: %s", id)
		return nil, err
	}

	return s.Repository.GetCardByID(cardID)
}

func (s *CardService) GetRandomCard() (*Card, error) {
	return s.Repository.GetRandomCard()
}
