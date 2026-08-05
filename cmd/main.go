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
	// config.Init()
	// logConfig := config.NewLogConfig()
	// dbConfig := config.NewDataBaseConfig()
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
	// HomeRepo := home.NewHomeRepository(db, logger)
	UserRepo := user.NewUserRepository(db)

	// Создание сервиса
	authService := auth.NewAuthService(UserRepo)

	// Создание handler
	home.NewHomeHandler(app, logger, store)
	auth.NewAuthHandler(app, logger, authService, store)

	app.Listen(":3001")
}
