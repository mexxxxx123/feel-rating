package card

import "gorm.io/gorm"

type Tag struct {
	gorm.Model
	Name string `gorm:"not null;uniqueIndex:idx_tag_name"`
}
