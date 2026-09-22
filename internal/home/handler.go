package home

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mexxxxx123/fin_manager_fullstack/views"
)

type HomeHandler struct {
}

func NewHomeHandler() *HomeHandler {
	return &HomeHandler{}
}

func (h *HomeHandler) Home(c *fiber.Ctx) error {

	// Рендерим компонент с использованием tadapter
	component := views.Main()
	c.Set("Content-Type", "text/html")
	return component.Render(c.Context(), c.Response().BodyWriter())
}
