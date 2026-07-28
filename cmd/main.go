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

	config.Init()
	logConfig := config.NewLogConfig()
	dbConfig := config.NewDataBaseConfig()
	logger := logger.NewLogger(logConfig)
	app := fiber.New()
	app.Use(fiberzerolog.New(fiberzerolog.Config{
		Logger: logger,
	}))

	store := session.New()
	dbpool := database.CreateDbPool(dbConfig, logger)
	repo := home.NewRepository(dbpool, logger)

	home.NewHomeHandler(app, logger, repo, store)

	app.Listen(":3001")
}
