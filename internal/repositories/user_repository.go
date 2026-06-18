package repositories

import (
	"gorm.io/gorm"
	"jangkar-news/internal/models"
)

type UserRepository struct{ DB *gorm.DB }

func NewUserRepository(db *gorm.DB) *UserRepository { return &UserRepository{DB: db} }
func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var u models.User
	err := r.DB.Where("email = ? AND is_active = ?", email, true).First(&u).Error
	return &u, err
}
func (r *UserRepository) FirstAdmin() (*models.User, error) {
	var u models.User
	err := r.DB.Where("role = ?", "admin").First(&u).Error
	return &u, err
}
