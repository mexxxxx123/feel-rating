package card

import (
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

func (s *CardService) GetAllCards() ([]Card, error) {
	return s.Repository.GetAllCards()
}
