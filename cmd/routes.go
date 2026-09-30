package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/auth"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/card"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/home"
	"github.com/mexxxxx123/fin_manager_fullstack/middleware"
)

type AppHandlers struct {
	Home *home.HomeHandler
	Auth *auth.AuthHandler
	Card *card.CardHandler
}

func registerRoutes(
	app *fiber.App,
	handlers AppHandlers,
	authMiddleware *middleware.AuthMiddleware,
) {
	app.Use(authMiddleware.LoadUser)

	app.Get("/loginPage", handlers.Auth.LoginPage)
	app.Post("/login", handlers.Auth.Login)
	app.Get("/registerPage", handlers.Auth.RegisterPage)
	app.Post("/register", handlers.Auth.Register)
	app.Get("/", handlers.Home.Home)

	authed := app.Group("", authMiddleware.RequireAuth)
	authed.Post("/logout", handlers.Auth.Logout)
	authed.Get("/createCardPage", handlers.Card.CreatePage)
	authed.Get("/card/:id", handlers.Card.CardDetails)
	authed.Post("/createCard", handlers.Card.Create)
}
