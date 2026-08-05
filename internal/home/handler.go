package home

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/mexxxxx123/fin_manager_fullstack/views"
	"github.com/rs/zerolog"
)

type HomeHandler struct {
	router fiber.Router
	logger *zerolog.Logger
	// repository *Repository
	store *session.Store
}

func NewHomeHandler(router fiber.Router, logger *zerolog.Logger,
	//  repo *Repository,
	store *session.Store) {
	h := &HomeHandler{
		router: router,
		logger: logger,
		// repository: repo,
		store: store,
	}

	router.Get("/", h.home)
}

func (h *HomeHandler) home(c *fiber.Ctx) error {
	// Get the session from the store
	sses, err := h.store.Get(c)
	if err != nil {
		panic(err)
	}
	userEmail := ""
	if email, ok := sses.Get("email").(string); ok {
		userEmail = email
	}
	// Добавляем email в контекст Fiber,
	// чтобы его можно было использовать в шаблонах
	c.Locals("email", userEmail)

	// Рендерим компонент с использованием tadapter
	component := views.Main()
	c.Set("Content-Type", "text/html")
	return component.Render(c.Context(), c.Response().BodyWriter())
}
