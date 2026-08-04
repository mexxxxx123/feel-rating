package main

import (
	"github.com/gofiber/fiber/v2/middleware/session"

	"github.com/gofiber/contrib/fiberzerolog"
	"github.com/gofiber/fiber/v2"
	"github.com/mexxxxx123/fin_manager_fullstack/config"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/home"
	"github.com/mexxxxx123/fin_manager_fullstack/pkg/database"
	"github.com/mexxxxx123/fin_manager_fullstack/pkg/logger"
)

func main() {

	// Конфиги
	config.Init()
	logConfig := config.NewLogConfig()
	dbConfig := config.NewDataBaseConfig()

	// Логгер
	logger := logger.NewLogger(logConfig)

	// Создание приложения
	app := fiber.New()
	app.Static("/public", "./public")
	app.Use(fiberzerolog.New(fiberzerolog.Config{
		Logger: logger,
	}))

	// Создание сессий
	store := session.New()

	// Создание пула соединений с базой данных
	dbpool := database.CreateDbPool(dbConfig, logger)

	// Создание репозитория
	repo := home.NewRepository(dbpool, logger)

	// Создание handler
	home.NewHomeHandler(app, logger, repo, store)

	app.Listen(":3001")
}
