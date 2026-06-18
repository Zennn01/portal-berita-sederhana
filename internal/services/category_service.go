package services

import (
	"jangkar-news/internal/models"
	"jangkar-news/internal/repositories"
	"jangkar-news/internal/utils"
)

type CategoryService struct {
	Categories *repositories.CategoryRepository
}

func NewCategoryService(categories *repositories.CategoryRepository) *CategoryService {
	return &CategoryService{Categories: categories}
}

func (s *CategoryService) Create(name, description string, isActive bool) error {
	slug := utils.Slugify(name)
	c := &models.Category{Name: name, Slug: slug, Description: description, IsActive: isActive}
	return s.Categories.Create(c)
}

func (s *CategoryService) Update(category *models.Category, name, description string, isActive bool) error {
	category.Name = name
	category.Description = description
	category.IsActive = isActive
	category.Slug = utils.Slugify(name)
	return s.Categories.Update(category)
}

func (s *CategoryService) Delete(id uint) error {
	return s.Categories.Delete(id)
}