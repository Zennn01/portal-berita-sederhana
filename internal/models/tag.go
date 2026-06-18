package models

import "time"

type Tag struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"size:120;not null"`
	Slug      string `gorm:"size:160;uniqueIndex;not null"`
	CreatedAt time.Time
	Articles  []Article `gorm:"many2many:article_tags;"`
}
