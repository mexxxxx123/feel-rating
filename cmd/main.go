package main

import (
	"github.com/gofiber/fiber/v2/middleware/session"

	"github.com/gofiber/contrib/fiberzerolog"
	"github.com/gofiber/fiber/v2"
	"github.com/mexxxxx123/fin_manager_fullstack/configs"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/auth"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/home"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/user"
	"github.com/mexxxxx123/fin_manager_fullstack/pkg/database"
	"github.com/mexxxxx123/fin_manager_fullstack/pkg/logger"
)

func main() {

	// Конфиги
	cfg := configs.LoadConfig()

	// Логгер
	logger := logger.NewLogger(&cfg.Log)

	// Создание приложения
	app := fiber.New()
	app.Static("/public", "./public")
	app.Use(fiberzerolog.New(fiberzerolog.Config{
		Logger: logger,
	}))

	// Создание сессий
	store := session.New()

	// Создание датабазы
	db := database.NewDb(cfg)

	// Создание репозитория
	UserRepo := user.NewUserRepository(db)

	// Создание сервиса
	authService := auth.NewAuthService(UserRepo)

	// Создание middleware
	authMiddleware := auth.NewAuthMiddleware(store, UserRepo)

	// Создание handler
	homeHandler := home.NewHomeHandler(app)
	auth.NewAuthHandler(auth.AuthHandlerDeps{
		Router:  app,
		Logger:  logger,
		Service: authService,
		Store:   store,
	})

	homeHandler.RegisterRoutes(app, authMiddleware.RequireAuth)

	logger.Info().Msg("Server is running on port 3001")
	err := app.Listen(":3001")
	if err != nil {
		logger.Error().Err(err).Msg("Failed to start server")
	}
}
