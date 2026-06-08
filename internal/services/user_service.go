package services

import (
	"github.com/kolozjnr/techgistblog/internal/models"
	"github.com/kolozjnr/techgistblog/internal/repositories"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	UserRepo *repositories.UserRepository
}

func NewUserService(UserRepo *repositories.UserRepository) *UserService {
	return &UserService{UserRepo: UserRepo}
}
func (s *UserService) CreateUser(user *models.User) error {
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashPassword)
	return s.UserRepo.CreateUser(user)
}
func (s *UserService) CheckPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}
func (s *UserService) UpdateUser(user *models.User) error {
	return s.UserRepo.UpdateUser(user)
}
