package controllers

import (
	"github.com/gin-gonic/gin"
	"jangkar-news/internal/repositories"
	"net/http"
)

type ArticleController struct {
	Articles   *repositories.ArticleRepository
	Categories *repositories.CategoryRepository
}

func NewArticleController(a *repositories.ArticleRepository, c *repositories.CategoryRepository) *ArticleController {
	return &ArticleController{a, c}
}
func (ctl *ArticleController) Detail(c *gin.Context) {
	a, err := ctl.Articles.FindPublishedBySlug(c.Param("slug"))
	if err != nil {
		c.HTML(404, "404.html", gin.H{"Title": "Berita tidak ditemukan"})
		return
	}
	ctl.Articles.IncrementViews(a)
	c.HTML(http.StatusOK, "article_detail.html", gin.H{"Title": a.Title, "Article": a, "Popular": ctl.Articles.Popular(5), "Categories": ctl.Categories.Active()})
}
func (ctl *ArticleController) Latest(c *gin.Context) {
	c.HTML(http.StatusOK, "category.html", gin.H{"Title": "Terkini", "Articles": ctl.Articles.Published(30), "Categories": ctl.Categories.Active()})
}
func (ctl *ArticleController) Popular(c *gin.Context) {
	c.HTML(http.StatusOK, "category.html", gin.H{"Title": "Terpopuler", "Articles": ctl.Articles.Popular(30), "Categories": ctl.Categories.Active()})
}
