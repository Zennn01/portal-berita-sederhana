package controllers

import (
	"github.com/gin-gonic/gin"
	"jangkar-news/internal/repositories"
	"net/http"
)

type CategoryController struct {
	Categories *repositories.CategoryRepository
	Articles   *repositories.ArticleRepository
}

func NewCategoryController(c *repositories.CategoryRepository, a *repositories.ArticleRepository) *CategoryController {
	return &CategoryController{c, a}
}
func (ctl *CategoryController) Show(c *gin.Context) {
	cat, err := ctl.Categories.FindBySlug(c.Param("slug"))
	if err != nil {
		c.HTML(404, "404.html", gin.H{"Title": "Kategori tidak ditemukan"})
		return
	}
	c.HTML(http.StatusOK, "category.html", gin.H{"Title": cat.Name, "Category": cat, "Articles": ctl.Articles.ByCategory(cat.ID), "Categories": ctl.Categories.Active()})
}
