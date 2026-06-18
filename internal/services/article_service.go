package services

import (
	"fmt"
	"time"

	"jangkar-news/internal/models"
	"jangkar-news/internal/repositories"
	"jangkar-news/internal/utils"
)

type ArticleService struct {
	Articles *repositories.ArticleRepository
}

func NewArticleService(articles *repositories.ArticleRepository) *ArticleService {
	return &ArticleService{Articles: articles}
}
func (s *ArticleService) Create(title, excerpt, content, thumbnail, status string, categoryID, authorID uint, isHeadline, isEditorPick bool) error {
	now := time.Now()
	slug := utils.Slugify(title)
	if isHeadline {
		_ = s.Articles.ClearHeadline()
	}
	a := &models.Article{Title: title, Slug: fmt.Sprintf("%s-%d", slug, now.Unix()), Excerpt: excerpt, Content: content, Thumbnail: thumbnail, Status: status, CategoryID: categoryID, AuthorID: authorID, IsHeadline: isHeadline, IsEditorPick: isEditorPick}
	if status == "published" {
		a.PublishedAt = &now
	}
	return s.Articles.Create(a)
}

func (s *ArticleService) Update(article *models.Article, title, excerpt, content, thumbnail, status string, categoryID uint, isHeadline, isEditorPick bool) error {
	if isHeadline {
		_ = s.Articles.ClearHeadline()
	}
	now := time.Now()
	article.Title = title
	article.Excerpt = excerpt
	article.Content = content
	article.Status = status
	article.CategoryID = categoryID
	article.IsHeadline = isHeadline
	article.IsEditorPick = isEditorPick
	if thumbnail != "" {
		article.Thumbnail = thumbnail
	}
	if status == "published" && article.PublishedAt == nil {
		article.PublishedAt = &now
	}
	return s.Articles.Update(article)
}
