package controllers

import (
	"github.com/gin-gonic/gin"
	"jangkar-news/internal/repositories"
	"net/http"
	"strings"
)

type SearchController struct {
	Articles   *repositories.ArticleRepository
	Categories *repositories.CategoryRepository
}

func NewSearchController(a *repositories.ArticleRepository, c *repositories.CategoryRepository) *SearchController {
	return &SearchController{a, c}
}
func (ctl *SearchController) Page(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	c.HTML(http.StatusOK, "search.html", gin.H{"Title": "Pencarian", "Query": q, "Articles": ctl.Articles.Search(q), "Categories": ctl.Categories.Active()})
}
func (ctl *SearchController) Partial(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	c.HTML(http.StatusOK, "search_results.html", gin.H{"Query": q, "Articles": ctl.Articles.Search(q)})
}
