package repositories

import (
	"gorm.io/gorm"
	"jangkar-news/internal/models"
)

type TagRepository struct{ DB *gorm.DB }

func NewTagRepository(db *gorm.DB) *TagRepository { return &TagRepository{DB: db} }
func (r *TagRepository) Popular(limit int) []models.Tag {
	var tags []models.Tag
	r.DB.Limit(limit).Find(&tags)
	return tags
}

func (r *TagRepository) All() []models.Tag {
	var tags []models.Tag
	r.DB.Order("name asc").Find(&tags)
	return tags
}

func (r *TagRepository) FindByID(id uint) (*models.Tag, error) {
	var t models.Tag
	err := r.DB.First(&t, id).Error
	return &t, err
}

func (r *TagRepository) Create(t *models.Tag) error {
	return r.DB.Create(t).Error
}

func (r *TagRepository) Update(t *models.Tag) error {
	return r.DB.Save(t).Error
}

func (r *TagRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Tag{}, id).Error
}
