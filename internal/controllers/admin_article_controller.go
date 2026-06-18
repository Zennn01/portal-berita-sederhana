package controllers

import (
	"github.com/gin-gonic/gin"
	"jangkar-news/internal/repositories"
	"jangkar-news/internal/services"
	"net/http"
	"strconv"
)

type AdminArticleController struct {
	Articles   *repositories.ArticleRepository
	Categories *repositories.CategoryRepository
	Service    *services.ArticleService
	Upload     *services.UploadService
}

func NewAdminArticleController(a *repositories.ArticleRepository, c *repositories.CategoryRepository, s *services.ArticleService) *AdminArticleController {
	return &AdminArticleController{a, c, s, services.NewUploadService()}
}
func (ctl *AdminArticleController) Dashboard(c *gin.Context) {
	c.HTML(http.StatusOK, "dashboard.html", gin.H{"Title": "Dashboard", "Articles": ctl.Articles.AllAdmin(), "Popular": ctl.Articles.Popular(5)})
}
func (ctl *AdminArticleController) Index(c *gin.Context) {
	c.HTML(http.StatusOK, "articles.html", gin.H{"Title": "Artikel", "Articles": ctl.Articles.AllAdmin()})
}
func (ctl *AdminArticleController) Create(c *gin.Context) {
	c.HTML(http.StatusOK, "article_form.html", gin.H{"Title": "Tambah Artikel", "Action": "/admin/articles", "Categories": ctl.Categories.Active()})
}
func (ctl *AdminArticleController) Store(c *gin.Context) {
	cid, _ := strconv.Atoi(c.PostForm("category_id"))
	status := c.PostForm("status")
	if status == "" {
		status = "draft"
	}
	thumbnail := ""
	if file, err := c.FormFile("thumbnail"); err == nil {
		path, err := ctl.Upload.SaveArticleThumbnail(c, file)
		if err != nil {
			c.HTML(http.StatusInternalServerError, "article_form.html", gin.H{"Title": "Tambah Artikel", "Categories": ctl.Categories.Active(), "Error": "Upload thumbnail gagal"})
			return
		}
		thumbnail = path
	}
	isHeadline := c.PostForm("is_headline") == "1"
	isEditorPick := c.PostForm("is_editor_pick") == "1"
	if err := ctl.Service.Create(c.PostForm("title"), c.PostForm("excerpt"), c.PostForm("content"), thumbnail, status, uint(cid), 1, isHeadline, isEditorPick); err != nil {
		c.HTML(http.StatusInternalServerError, "article_form.html", gin.H{"Title": "Tambah Artikel", "Categories": ctl.Categories.Active(), "Error": "Artikel gagal disimpan"})
		return
	}
	c.Redirect(302, "/admin/articles")
}

func (ctl *AdminArticleController) Edit(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	article, err := ctl.Articles.FindByID(uint(id))
	if err != nil {
		c.HTML(http.StatusNotFound, "admin_placeholder.html", gin.H{"Title": "Artikel tidak ditemukan"})
		return
	}
	c.HTML(http.StatusOK, "article_form.html", gin.H{"Title": "Edit Artikel", "Action": "/admin/articles/" + c.Param("id") + "/update", "Article": article, "Categories": ctl.Categories.Active()})
}

func (ctl *AdminArticleController) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	article, err := ctl.Articles.FindByID(uint(id))
	if err != nil {
		c.HTML(http.StatusNotFound, "admin_placeholder.html", gin.H{"Title": "Artikel tidak ditemukan"})
		return
	}
	cid, _ := strconv.Atoi(c.PostForm("category_id"))
	status := c.PostForm("status")
	if status == "" {
		status = "draft"
	}
	thumbnail := ""
	if file, err := c.FormFile("thumbnail"); err == nil {
		path, err := ctl.Upload.SaveArticleThumbnail(c, file)
		if err != nil {
			c.HTML(http.StatusInternalServerError, "article_form.html", gin.H{"Title": "Edit Artikel", "Action": "/admin/articles/" + c.Param("id") + "/update", "Article": article, "Categories": ctl.Categories.Active(), "Error": "Upload thumbnail gagal"})
			return
		}
		thumbnail = path
	}
	isHeadline := c.PostForm("is_headline") == "1"
	isEditorPick := c.PostForm("is_editor_pick") == "1"
	if err := ctl.Service.Update(article, c.PostForm("title"), c.PostForm("excerpt"), c.PostForm("content"), thumbnail, status, uint(cid), isHeadline, isEditorPick); err != nil {
		c.HTML(http.StatusInternalServerError, "article_form.html", gin.H{"Title": "Edit Artikel", "Action": "/admin/articles/" + c.Param("id") + "/update", "Article": article, "Categories": ctl.Categories.Active(), "Error": "Artikel gagal diupdate"})
		return
	}
	c.Redirect(302, "/admin/articles")
}

func (ctl *AdminArticleController) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := ctl.Articles.Delete(uint(id)); err != nil {
		c.HTML(http.StatusInternalServerError, "admin_placeholder.html", gin.H{"Title": "Artikel gagal dihapus"})
		return
	}
	c.Redirect(302, "/admin/articles")
}

func (ctl *AdminArticleController) Placeholder(name string) gin.HandlerFunc {
	return func(c *gin.Context) { c.HTML(http.StatusOK, "admin_placeholder.html", gin.H{"Title": name}) }
}
