package card

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/a-h/templ"
	"github.com/gobuffalo/validate"
	"github.com/gobuffalo/validate/validators"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/mexxxxx123/fin_manager_fullstack/pkg/tadapter"
	"github.com/mexxxxx123/fin_manager_fullstack/views"
	"github.com/mexxxxx123/fin_manager_fullstack/views/components"
	"github.com/rs/zerolog"
)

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

func (h *CardHandler) Create(c *fiber.Ctx) error {
	var component templ.Component

	// Получаем форму и валидируем её
	form, errors := GetFormAndValidate(c)

	// Если есть ошибки валидации, логируем их и
	//  возвращаем уведомление пользователю
	if len(errors.Errors) > 0 {
		for key, value := range errors.Errors {
			for value1 := range value {
				h.Logger.Error().Msg(errors.Errors[key][value1])
			}
		}
		component = components.Notification("Введены некорректные данные", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusBadRequest)
	}

	// Сохраняем изображение карточки на сервере
	ImagePath, err := h.SaveImage(c)
	if err != nil {
		h.Logger.Error().Err(err).Msg("Failed to save card image")
		component = components.Notification("Ошибка при создании карты", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusBadRequest)
	}

	// Получаем userID из контекста, который был установлен в middleware авторизации
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		h.Logger.Error().Msg("userID отсутствует после middleware авторизации")
		component = components.Notification("Ошибка при создании карты", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusInternalServerError)
	}

	_, err = h.Service.createCard(CardCreateParams{
		AuthorID:    userID,
		ImageURL:    ImagePath,
		Title:       form.Title,
		Description: form.Description,
		Tags:        form.Tags,
	})
	if err != nil {
		h.Logger.Error().Err(err).Msg("Failed to create card")
		component = components.Notification("Ошибка при создании карты", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusInternalServerError)
	}

	return c.SendString("createCard")
}

func (h *CardHandler) SaveImage(c *fiber.Ctx) (string, error) {
	Image, err := c.FormFile("CardImage")
	if err != nil {
		return "", err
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
	}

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
	)
	return form, errors
}
