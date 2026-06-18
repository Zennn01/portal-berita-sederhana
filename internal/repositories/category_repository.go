package repositories

import (
	"gorm.io/gorm"
	"jangkar-news/internal/models"
)

type CategoryRepository struct{ DB *gorm.DB }

func NewCategoryRepository(db *gorm.DB) *CategoryRepository { return &CategoryRepository{DB: db} }
func (r *CategoryRepository) Active() []models.Category {
	var c []models.Category
	r.DB.Where("is_active = ?", true).Order("name asc").Find(&c)
	return c
}
func (r *CategoryRepository) FindBySlug(slug string) (*models.Category, error) {
	var c models.Category
	err := r.DB.Where("slug = ?", slug).First(&c).Error
	return &c, err
}

func (r *CategoryRepository) All() []models.Category {
	var c []models.Category
	r.DB.Order("name asc").Find(&c)
	return c
}

func (r *CategoryRepository) FindByID(id uint) (*models.Category, error) {
	var c models.Category
	err := r.DB.First(&c, id).Error
	return &c, err
}

func (r *CategoryRepository) Create(c *models.Category) error {
	return r.DB.Create(c).Error
}

func (r *CategoryRepository) Update(c *models.Category) error {
	return r.DB.Save(c).Error
}

func (r *CategoryRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Category{}, id).Error
}
