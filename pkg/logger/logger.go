package logger

import (
	"os"

	"github.com/mexxxxx123/fin_manager_fullstack/configs"
	"github.com/rs/zerolog"
)

func NewLogger(conf *configs.LogConfig) *zerolog.Logger {
	zerolog.SetGlobalLevel(zerolog.Level(conf.Level))
	var logger zerolog.Logger
	if conf.Format == "json" {
		logger = zerolog.New(os.Stderr).With().Timestamp().Logger()
	} else {
		consoleWriter := zerolog.ConsoleWriter{Out: os.Stdout}
		logger = zerolog.New(consoleWriter).With().Timestamp().Logger()
	}

	return &logger
}
