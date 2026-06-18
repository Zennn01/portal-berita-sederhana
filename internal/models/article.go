package models

import "time"

type Article struct {
	ID           uint   `gorm:"primaryKey"`
	CategoryID   uint   `gorm:"index"`
	AuthorID     uint   `gorm:"index"`
	EditorID     *uint  `gorm:"index"`
	Title        string `gorm:"size:220;not null"`
	Slug         string `gorm:"size:260;uniqueIndex;not null"`
	Excerpt      string `gorm:"type:text"`
	Content      string `gorm:"type:longtext"`
	Thumbnail    string `gorm:"size:255"`
	Status       string `gorm:"size:30;index;not null;default:draft"`
	IsHeadline   bool   `gorm:"default:false"`
	IsEditorPick bool   `gorm:"default:false"`
	Views        uint   `gorm:"default:0"`
	PublishedAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Category     Category
	Author       User  `gorm:"foreignKey:AuthorID"`
	Editor       User  `gorm:"foreignKey:EditorID"`
	Tags         []Tag `gorm:"many2many:article_tags;"`
}
