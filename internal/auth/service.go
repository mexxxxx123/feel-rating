package auth

import (
	"errors"
	"log"

	"github.com/mexxxxx123/fin_manager_fullstack/internal/user"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *user.UserRepository
}

func NewAuthService(repo *user.UserRepository) *AuthService {
	return &AuthService{
		userRepo: repo,
	}
}

func (s *AuthService) RegisterUser(email, password string) error {
	existedUser, err := s.userRepo.FindByEmail(email)
	if existedUser != nil {
		log.Println("User already exists")
		return errors.New(ErrUserExist)
	}
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Println(err)
		return err
	}

	user := &user.User{
		Email:    email,
		Password: string(hashPassword),
	}

	_, err = s.userRepo.Create(user)
	if err != nil {
		log.Println(err)
		return err
	}
	return nil
}

func (s *AuthService) LoginUser(email, password string) (*user.User, error) {
	existedUser, err := s.userRepo.FindByEmail(email)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	bcryptErr := bcrypt.CompareHashAndPassword([]byte(existedUser.Password), []byte(password))
	if bcryptErr != nil {
		log.Println(bcryptErr)
		return nil, errors.New(ErrInvalidPassword)
	}
	return existedUser, nil
}
