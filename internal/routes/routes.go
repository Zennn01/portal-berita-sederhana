package routes

import (
	"jangkar-news/internal/controllers"
	"jangkar-news/internal/middleware"
	"jangkar-news/internal/repositories"
	"jangkar-news/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()
	_ = r.SetTrustedProxies(nil)
	r.Static("/static", "./web/static")
	r.Static("/uploads", "./uploads")
	r.LoadHTMLGlob("web/templates/**/*")

	articles := repositories.NewArticleRepository(db)
	categories := repositories.NewCategoryRepository(db)
	tags := repositories.NewTagRepository(db)
	users := repositories.NewUserRepository(db)

	home := controllers.NewHomeController(articles, categories, tags)
	articleCtl := controllers.NewArticleController(articles, categories)
	categoryCtl := controllers.NewCategoryController(categories, articles)
	searchCtl := controllers.NewSearchController(articles, categories)
	authCtl := controllers.NewAuthController(services.NewAuthService(users))
	adminArticles := controllers.NewAdminArticleController(articles, categories, services.NewArticleService(articles))

	r.GET("/", home.Index)
	r.GET("/berita/:slug", articleCtl.Detail)
	r.GET("/kategori/:slug", categoryCtl.Show)
	r.GET("/tag/:slug", searchCtl.Page)
	r.GET("/terkini", articleCtl.Latest)
	r.GET("/terpopuler", articleCtl.Popular)
	r.GET("/search", searchCtl.Page)
	r.GET("/tentang-kami", home.StaticPage("Tentang Kami", "about.html"))
	r.GET("/redaksi", home.StaticPage("Redaksi", "redaksi.html"))
	r.GET("/kontak", home.StaticPage("Kontak", "contact.html"))
	r.GET("/partial/search", searchCtl.Partial)

	r.GET("/admin/login", authCtl.LoginPage)
	r.POST("/admin/login", authCtl.Login)
	r.GET("/admin/logout", authCtl.Logout)
	admin := r.Group("/admin", middleware.AdminAuth())
	admin.GET("/dashboard", adminArticles.Dashboard)
	admin.GET("/articles", adminArticles.Index)
	admin.GET("/articles/create", adminArticles.Create)
	admin.POST("/articles", adminArticles.Store)
	admin.GET("/articles/:id/edit", adminArticles.Edit)
	admin.POST("/articles/:id/update", adminArticles.Update)
	admin.POST("/articles/:id/delete", adminArticles.Delete)
	admin.GET("/categories", adminArticles.Placeholder("Kategori"))
	admin.GET("/tags", adminArticles.Placeholder("Tag"))
	admin.GET("/banners", adminArticles.Placeholder("Banner"))
	admin.GET("/settings", adminArticles.Placeholder("Settings"))

	r.POST("/partial/admin/articles/:id/status", adminArticles.Placeholder("Status Artikel"))
	r.POST("/partial/admin/articles/:id/headline", adminArticles.Placeholder("Headline Artikel"))
	r.POST("/partial/admin/articles/:id/editor-pick", adminArticles.Placeholder("Editor Pick"))
	r.GET("/partial/articles/load-more", searchCtl.Partial)

	return r
}
