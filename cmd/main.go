package main

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2/middleware/session"

	"github.com/gofiber/contrib/fiberzerolog"
	"github.com/gofiber/fiber/v2"
	"github.com/mexxxxx123/fin_manager_fullstack/configs"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/auth"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/card"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/home"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/user"
	"github.com/mexxxxx123/fin_manager_fullstack/middleware"
	"github.com/mexxxxx123/fin_manager_fullstack/pkg/database"
	"github.com/mexxxxx123/fin_manager_fullstack/pkg/logger"
	"github.com/mexxxxx123/fin_manager_fullstack/pkg/tadapter"
	"github.com/mexxxxx123/fin_manager_fullstack/views/components"
)

func main() {

	// Конфиги
	cfg := configs.LoadConfig()

	// Логгер
	logger := logger.NewLogger(&cfg.Log)

	// Создание приложения
	app := fiber.New(fiber.Config{
		BodyLimit: 12 * 1024 * 1024,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			status := http.StatusInternalServerError
			message := "Не удалось выполнить запрос"

			var fiberError *fiber.Error
			if errors.As(err, &fiberError) {
				status = fiberError.Code
			}

			if status == http.StatusRequestEntityTooLarge {
				message = "Изображение слишком большое. Максимальный размер — 10 МБ"
			}

			logger.Error().Err(err).Int("status", status).Msg("Request failed")

			if c.Get("HX-Request") == "true" {
				return tadapter.Render(
					c,
					components.Notification(message, components.NotificationFail),
					status,
				)
			}

			return fiber.DefaultErrorHandler(c, err)
		},
	})
	app.Static("/public", "./public")
	app.Static("/uploads", "./uploads")
	app.Use(fiberzerolog.New(fiberzerolog.Config{
		Logger: logger,
	}))

	// Создание сессий
	store := session.New()

	// Создание датабазы
	db := database.NewDb(cfg)

	// Создание репозитория
	UserRepo := user.NewUserRepository(db)
	CardRepo := card.NewCardRepository(db, logger)

	// Создание сервиса
	authService := auth.NewAuthService(UserRepo)
	cardService := card.NewCardService(CardRepo, logger)

	// Создание middleware
	authMiddleware := middleware.NewAuthMiddleware(store, UserRepo)

	// Создание handler
	homeHandler := home.NewHomeHandler(home.HomeHandlerDeps{
		Logger:  logger,
		Service: cardService,
	})
	authHandler := auth.NewAuthHandler(auth.AuthHandlerDeps{
		Logger:  logger,
		Service: authService,
		Store:   store,
	})
	cardHandler := card.NewCardHandler(card.CardHandlerDeps{
		Logger:  logger,
		Service: cardService,
	})

	registerRoutes(app, AppHandlers{
		Home: homeHandler,
		Auth: authHandler,
		Card: cardHandler,
	}, authMiddleware)

	logger.Info().Msg("Server is running on port 3001")
	err := app.Listen(":3001")
	if err != nil {
		logger.Error().Err(err).Msg("Failed to start server")
	}
}
