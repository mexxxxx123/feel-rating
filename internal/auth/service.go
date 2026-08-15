package auth

import (
	"errors"
	"log"

	"github.com/mexxxxx123/fin_manager_fullstack/internal/user"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo *user.UserRepository
}

func NewAuthService(repo *user.UserRepository) *AuthService {
	return &AuthService{
		userRepo: repo,
	}
}

func (s *AuthService) RegisterUser(email, password string) (*user.User, error) {
	_, err := s.userRepo.FindByEmail(email)
	switch {
	case err == nil:
		return nil, errors.New("user already exists")
	case errors.Is(err, gorm.ErrRecordNotFound):

	default:
		log.Println(err)
		return nil, err
	}

	hashPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	user := &user.User{
		Email:    email,
		Password: string(hashPassword),
	}

	_, err = s.userRepo.Create(user)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	return user, nil
}

func (s *AuthService) LoginUser(email, password string) (*user.User, error) {
	existedUser, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, err

	}
	bcryptErr := bcrypt.CompareHashAndPassword([]byte(existedUser.Password), []byte(password))
	if bcryptErr != nil {
		log.Println(bcryptErr)
		return nil, errors.New(ErrInvalidPassword)
	}
	return existedUser, nil
}
