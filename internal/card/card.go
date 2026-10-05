package card

import (
	"github.com/mexxxxx123/fin_manager_fullstack/internal/user"
	"gorm.io/gorm"
)

type Card struct {
	gorm.Model
	AuthorID    uint      `gorm:"not null"`
	Author      user.User `gorm:"foreignKey:AuthorID"`
	Title       string    `gorm:"not null"`
	Description string
	ImageURL    string

	Ratings []Rating `gorm:"foreignKey:CardID"`
	Tags    []Tag    `gorm:"many2many:card_tags;"`
}
