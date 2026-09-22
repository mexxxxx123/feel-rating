package main

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/card"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/user"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	err := godotenv.Load(".env")

	if err != nil {
		panic(err)
	}
	db, err := gorm.Open(postgres.Open(os.Getenv("DSN")), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	err = db.AutoMigrate(&user.User{}, &card.Card{}, &card.Tag{}, &card.Rating{})
	if err != nil {
		panic(err)
	}
}
