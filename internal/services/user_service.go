package services

import (
	"log"

	"github.com/kolozjnr/techgistblog/internal/models"
	"github.com/kolozjnr/techgistblog/internal/repositories"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	UserRepo    *repositories.UserRepository
	mailService *EmailService
}

func NewUserService(UserRepo *repositories.UserRepository, mailService *EmailService) *UserService {
	return &UserService{UserRepo: UserRepo, mailService: mailService}
}
func (s *UserService) CreateUser(user *models.User) error {
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashPassword)
	err = s.UserRepo.CreateUser(user)
	if err != nil {
		return err
	}
	go func(email, uName string) {
		err := s.mailService.SendWelcomeEmail(email, uName)
		if err != nil {
			log.Printf("Failed to send welcome email to %s: %v", email, err)
		}
	}(user.Email, user.Name)
	return nil
}
func (s *UserService) CheckPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

func (s *UserService) UpdateUser(user *models.User) error {
	return s.UserRepo.UpdateUser(user)
}
func (s *UserService) GetUserByID(id int) (*models.User, error) {
	return s.UserRepo.GetUserByID(id)
}
