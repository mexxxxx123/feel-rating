package card

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/a-h/templ"
	"github.com/gobuffalo/validate"
	"github.com/gobuffalo/validate/validators"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/mexxxxx123/fin_manager_fullstack/pkg/tadapter"
	"github.com/mexxxxx123/fin_manager_fullstack/views"
	"github.com/mexxxxx123/fin_manager_fullstack/views/components"
	"github.com/mexxxxx123/fin_manager_fullstack/views/widgets"
	"github.com/rs/zerolog"
)

const maxImageSize int64 = 10 * 1024 * 1024

var errImageTooLarge = errors.New("image is too large")

type CardHandler struct {
	Logger  *zerolog.Logger
	Service *CardService
}

type CardHandlerDeps struct {
	Logger  *zerolog.Logger
	Service *CardService
}

func NewCardHandler(deps CardHandlerDeps) *CardHandler {
	return &CardHandler{
		Logger:  deps.Logger,
		Service: deps.Service,
	}
}

func (h *CardHandler) CreatePage(c *fiber.Ctx) error {
	//Рендерим компонент
	component := views.CreateCard()
	return tadapter.Render(c, component, http.StatusOK)
}

func (h *CardHandler) CardDetails(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "random" {
		card, err := h.Service.GetRandomCard()
		if err != nil {
			h.Logger.Error().Err(err).Msg("Error retrieving random card")
			component := components.Notification("Ошибка при получении случайной карточки", components.NotificationFail)
			return tadapter.Render(c, component, http.StatusInternalServerError)
		}
		return c.Redirect("/card/"+fmt.Sprint(card.ID), http.StatusSeeOther)
	}
	card, err := h.Service.GetCardByID(id)
	if err != nil {
		h.Logger.Error().Err(err).Msgf("Error retrieving card with ID %s", id)
		component := components.Notification("Карточка не найдена", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusNotFound)
	}

	tags := make([]string, 0, len(card.Tags))
	for _, tag := range card.Tags {
		tags = append(tags, tag.Name)
	}

	component := views.CardDetails(widgets.CardFront{
		ID:          card.ID,
		ImageUrl:    card.ImageURL,
		Title:       card.Title,
		Description: card.Description,
		AuthorEmail: card.Author.Email,
		Tags:        tags,
		CreatedAt:   card.CreatedAt.Format("02.01.2006"),
	})
	return tadapter.Render(c, component, http.StatusOK)
}

func (h *CardHandler) Create(c *fiber.Ctx) error {
	var component templ.Component

	// Получаем форму и валидируем её
	form, validationErrors := GetFormAndValidate(c)

	// Если есть ошибки валидации, логируем их и
	//  возвращаем уведомление пользователю
	if len(validationErrors.Errors) > 0 {
		for key, value := range validationErrors.Errors {
			for value1 := range value {
				h.Logger.Error().Msg(validationErrors.Errors[key][value1])
			}
		}
		component = components.Notification("Введены некорректные данные", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusBadRequest)
	}

	// Сохраняем изображение карточки на сервере
	ImagePath, err := h.SaveImage(c)
	if err != nil {
		h.Logger.Error().Err(err).Msg("Failed to save card image")
		message := "Ошибка при сохранении изображения"
		if errors.Is(err, errImageTooLarge) {
			message = "Изображение слишком большое. Максимальный размер — 10 МБ"
		}
		component = components.Notification(message, components.NotificationFail)
		return tadapter.Render(c, component, http.StatusBadRequest)
	}

	// Получаем userID из контекста, который был установлен в middleware авторизации
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		h.Logger.Error().Msg("userID отсутствует после middleware авторизации")
		component = components.Notification("Ошибка при создании карты", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusInternalServerError)
	}

	if err != nil {
		h.Logger.Error().Err(err).Msg("Failed to convert string Rating into int16")
		component = components.Notification("Неправильный рейтинг", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusInternalServerError)
	}

	rating, err := strconv.ParseInt(s, 10, 16)

	//Создаем карточку
	_, err = h.Service.createCard(CardCreateParams{
		AuthorID:    userID,
		ImageURL:    ImagePath,
		Title:       form.Title,
		Description: form.Description,
		Tags:        form.Tags,
		Rating:      int16(rating),
	})
	if err != nil {
		h.Logger.Error().Err(err).Msg("Failed to create card")
		component = components.Notification("Ошибка при создании карты", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusInternalServerError)
	}

	c.Set("HX-Redirect", "/")
	return c.SendStatus(http.StatusOK)

}

func (h *CardHandler) SaveImage(c *fiber.Ctx) (string, error) {
	Image, err := c.FormFile("CardImage")
	if err != nil {
		return "", err
	}
	if Image.Size > maxImageSize {
		return "", errImageTooLarge
	}
	uploadDir := "./uploads/cardImages/"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", err
	}

	ext := filepath.Ext(Image.Filename)
	Image.Filename = uuid.NewString() + ext
	ImagePath := uploadDir + Image.Filename
	err = c.SaveFile(Image, ImagePath)

	if err != nil {
		return "", err
	}
	imageURL := "/uploads/cardImages/" + Image.Filename
	return imageURL, nil
}

func GetFormAndValidate(c *fiber.Ctx) (CardInput, *validate.Errors) {
	form := CardInput{
		Title:       c.FormValue("CardTitle"),
		Description: c.FormValue("CardDescription"),
		Tags:        c.FormValue("CardTags"),
		Rating:      c.FormValue("CardRating"),
	}

	rating, _ := strconv.Atoi(form.Rating)

	errors := validate.Validate(
		&validators.StringIsPresent{
			Name:    "Title",
			Field:   form.Title,
			Message: "Не задано название",
		},
		&validators.StringIsPresent{
			Name:    "Description",
			Field:   form.Description,
			Message: "Не задано описание",
		},
		&validators.StringIsPresent{
			Name:    "Tags",
			Field:   form.Tags,
			Message: "Не заданы теги",
		},
		&validators.IntIsPresent{
			Name:    "Rating",
			Field:   rating,
			Message: "Рейтинг должен быть числом",
		},
		&validators.IntIsGreaterThan{
			Name:     "Rating",
			Field:    rating,
			Compared: -1, // Чтобы включить 0, сравниваем с -1
			Message:  "Рейтинг не может быть меньше 0",
		},

		// Проверяем, что рейтинг меньше или равен 100
		&validators.IntIsLessThan{
			Name:     "Rating",
			Field:    rating,
			Compared: 101, // Чтобы включить 100, сравниваем с 101
			Message:  "Рейтинг не может быть больше 100",
		},
	)
	return form, errors
}
