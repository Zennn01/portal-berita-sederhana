package controllers

import (
	"github.com/gin-gonic/gin"
	"jangkar-news/internal/repositories"
	"net/http"
)

type HomeController struct {
	Articles   *repositories.ArticleRepository
	Categories *repositories.CategoryRepository
	Tags       *repositories.TagRepository
}

func NewHomeController(a *repositories.ArticleRepository, c *repositories.CategoryRepository, t *repositories.TagRepository) *HomeController {
	return &HomeController{a, c, t}
}
func (ctl *HomeController) Index(c *gin.Context) {
	c.HTML(http.StatusOK, "home.html", gin.H{"Title": "Jangkar", "Headline": ctl.Articles.Headline(), "Articles": ctl.Articles.Published(12), "Popular": ctl.Articles.Popular(5), "Categories": ctl.Categories.Active(), "Tags": ctl.Tags.Popular(12)})
}
func (ctl *HomeController) StaticPage(title, template string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.HTML(http.StatusOK, template, gin.H{"Title": title, "Categories": ctl.Categories.Active()})
	}
}
