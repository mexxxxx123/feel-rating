package home

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/card"
	"github.com/mexxxxx123/fin_manager_fullstack/views"
	"github.com/mexxxxx123/fin_manager_fullstack/views/components"
	"github.com/rs/zerolog"
)

type HomeHandler struct {
	Logger  *zerolog.Logger
	Service *card.CardService
}

type HomeHandlerDeps struct {
	Logger  *zerolog.Logger
	Service *card.CardService
}

func NewHomeHandler(deps HomeHandlerDeps) *HomeHandler {
	return &HomeHandler{
		Logger:  deps.Logger,
		Service: deps.Service,
	}
}

func (h *HomeHandler) Home(c *fiber.Ctx) error {
	sortMode := card.ParseSortMode(c.Query("sort"))
	cards, err := h.Service.GetAllCards(sortMode)
	if err != nil {
		h.Logger.Error().Err(err).Msg("Error retrieving cards in home handler")
		return err
	}
	h.Logger.Info().
		Int("cards_count", len(cards)).
		Msg("Cards loaded")
	for _, card := range cards {
		for _, tag := range card.Tags {
			h.Logger.Info().Msgf("Card ID: %d, Title: %s, Tag: %s", card.ID, card.Title, tag.Name)
		}
	}
	var cardsFront []components.CardFront
	for _, card := range cards {
		// Конвертируем теги в []string для передачи в компонент
		cardTags := make([]string, len(card.Tags))
		for i, tag := range card.Tags {
			cardTags[i] = tag.Name
		}
		// Создаем компонент CardFront с данными карточки
		cardsFront = append(cardsFront, components.CardFront{
			ID:          card.ID,
			Title:       card.Title,
			Description: card.Description,
			ImageUrl:    card.ImageURL,
			AuthorEmail: card.Author.Email,
			Tags:        cardTags,
		})
	}

	// Рендерим компонент с использованием tadapter
	component := views.Main(cardsFront, string(sortMode))
	c.Set("Content-Type", "text/html")
	return component.Render(c.Context(), c.Response().BodyWriter())
}
