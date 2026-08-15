package home

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mexxxxx123/fin_manager_fullstack/views"
)

type HomeHandler struct {
}

func NewHomeHandler(router fiber.Router) *HomeHandler {
	h := &HomeHandler{}
	return h
}

func (h *HomeHandler) RegisterRoutes(
	router fiber.Router,
	middleware ...fiber.Handler,
) {
	handlers := append(middleware, h.home)
	router.Get("/", handlers...)
}

func (h *HomeHandler) home(c *fiber.Ctx) error {

	// Рендерим компонент с использованием tadapter
	component := views.Main()
	c.Set("Content-Type", "text/html")
	return component.Render(c.Context(), c.Response().BodyWriter())
}
