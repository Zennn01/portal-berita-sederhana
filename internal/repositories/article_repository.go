package repositories

import (
	"jangkar-news/internal/models"

	"gorm.io/gorm"
)

type ArticleRepository struct{ DB *gorm.DB }

func NewArticleRepository(db *gorm.DB) *ArticleRepository { return &ArticleRepository{DB: db} }

func (r *ArticleRepository) Published(limit int) []models.Article {
	var articles []models.Article
	r.DB.Preload("Category").Preload("Author").Where("status = ?", "published").Order("published_at desc, created_at desc").Limit(limit).Find(&articles)
	return articles
}

func (r *ArticleRepository) Popular(limit int) []models.Article {
	var articles []models.Article
	r.DB.Preload("Category").Where("status = ?", "published").Order("views desc, published_at desc").Limit(limit).Find(&articles)
	return articles
}

func (r *ArticleRepository) Headline() *models.Article {
	var article models.Article
	if err := r.DB.Preload("Category").Preload("Author").Where("status = ? AND is_headline = ?", "published", true).Order("published_at desc").First(&article).Error; err != nil {
		return nil
	}
	return &article
}

func (r *ArticleRepository) FindPublishedBySlug(slug string) (*models.Article, error) {
	var article models.Article
	err := r.DB.Preload("Category").Preload("Author").Preload("Tags").Where("slug = ? AND status = ?", slug, "published").First(&article).Error
	return &article, err
}

func (r *ArticleRepository) IncrementViews(article *models.Article) {
	r.DB.Model(article).UpdateColumn("views", gorm.Expr("views + ?", 1))
}

func (r *ArticleRepository) ByCategory(categoryID uint) []models.Article {
	var articles []models.Article
	r.DB.Preload("Category").Where("category_id = ? AND status = ?", categoryID, "published").Order("published_at desc").Find(&articles)
	return articles
}

func (r *ArticleRepository) Search(q string) []models.Article {
	var articles []models.Article
	like := "%" + q + "%"
	r.DB.Preload("Category").Where("status = ? AND (title LIKE ? OR excerpt LIKE ? OR content LIKE ?)", "published", like, like, like).Order("published_at desc").Limit(20).Find(&articles)
	return articles
}

func (r *ArticleRepository) AllAdmin() []models.Article {
	var articles []models.Article
	r.DB.Preload("Category").Order("created_at desc").Find(&articles)
	return articles
}

func (r *ArticleRepository) Create(article *models.Article) error { return r.DB.Create(article).Error }

func (r *ArticleRepository) FindByID(id uint) (*models.Article, error) {
	var article models.Article
	err := r.DB.Preload("Category").Preload("Tags").First(&article, id).Error
	return &article, err
}

func (r *ArticleRepository) Update(article *models.Article) error {
	return r.DB.Save(article).Error
}

func (r *ArticleRepository) Delete(id uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		var article models.Article
		if err := tx.Preload("Tags").First(&article, id).Error; err != nil {
			return err
		}
		if err := tx.Model(&article).Association("Tags").Clear(); err != nil {
			return err
		}
		return tx.Delete(&article).Error
	})
}

func (r *ArticleRepository) ClearHeadline() error {
	return r.DB.Model(&models.Article{}).Where("is_headline = ?", true).Update("is_headline", false).Error
}
