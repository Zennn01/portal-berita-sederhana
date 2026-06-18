package services

import (
	"jangkar-news/internal/models"
	"jangkar-news/internal/repositories"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct{ Users *repositories.UserRepository }

func NewAuthService(users *repositories.UserRepository) *AuthService {
	return &AuthService{Users: users}
}
func (s *AuthService) Login(email, password string) (*models.User, bool) {
	u, err := s.Users.FindByEmail(email)
	if err != nil {
		return nil, false
	}
	return u, bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) == nil
}
