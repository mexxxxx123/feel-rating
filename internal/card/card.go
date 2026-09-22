package card

import "gorm.io/gorm"

type Card struct {
	gorm.Model
	AuthorID    uint   `gorm:"not null"`
	Title       string `gorm:"not null"`
	Description string
	ImageURL    string

	Tags []Tag `gorm:"many2many:card_tags;"`
}
