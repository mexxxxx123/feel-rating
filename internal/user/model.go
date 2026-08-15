package user

import "gorm.io/gorm"

type User struct {
	gorm.Model
	// Name     string
	Email    string `gorm:"uniqueIndex;not null"`
	Password string
}

func NewUser(name string, password string, email string) *User {
	user := &User{
		// Name:     name,
		Email:    email,
		Password: password,
	}
	return user
}
