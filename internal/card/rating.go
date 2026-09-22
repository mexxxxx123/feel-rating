package card

import "gorm.io/gorm"

type Rating struct {
	gorm.Model
	UserID uint  `gorm:"not null;uniqueIndex:idx_rating_user_card"`
	CardID uint  `gorm:"not null;uniqueIndex:idx_rating_user_card"`
	Value  int16 `gorm:"not null;check:rating_value_range,value >= 0 AND value <= 100"`
}
